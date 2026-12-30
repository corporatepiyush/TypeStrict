// Fusion: a pipeline of `map` and `filter` ending in a `fold`, `len`, `count`, `sum` or another
// list is one loop with no list in between. The pipeline is followed into top-level functions,
// across files: `total(pick(xs))` is one loop too.
package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// stage is one `map` or `filter` waiting to be folded into a single loop.
type stage struct {
	kind  string // map, filter or enumerate (which has no function)
	fn    *node
	level int // how many inlined functions it is inside
}

// inlined is a helper function whose pipeline is being pulled into its caller's loop.
type inlined struct {
	name string
	fn   *node
	args []*node
}

// pipeline is a source and its stages, compiled together so no intermediate list is built.
type pipeline struct {
	source *node
	stages []stage // in the order they run
	calls  []inlined
}

// names is what a program binds where: what is shared by all of it, and what is local to some
// part, which an inlined body must not be confused by.
type names struct {
	functions map[string]*node // top-level `const f = (...) => ...`
	top       map[string]bool
	local     map[string]bool
}

// programNames indexes top-level names, which fusion needs to know what it may inline.
func programNames(root *node) names {
	n := names{map[string]*node{}, map[string]bool{}, map[string]bool{}}
	for _, s := range root.kids {
		if s.kind != kVarStmt {
			continue
		}
		d := s.child(kVarDeclList).child(kVarDecl)
		n.top[d.kids[0].text] = true
		if fn := d.kids[len(d.kids)-1]; fn.kind == kArrowFn {
			n.functions[d.kids[0].text] = fn
		}
	}
	var visit func(x *node)
	visit = func(x *node) {
		if len(x.kids) > 0 && (x.kind == kParameter || x.kind == kBinding || x.kind == kVarDecl && x.parent.parent.parent != root) {
			for _, id := range identifiers(x.kids[0]) {
				n.local[id] = true
			}
			if x.kind == kBinding {
				n.local[x.kids[len(x.kids)-1].text] = true
			}
		}
		for _, k := range x.kids {
			visit(k)
		}
	}
	visit(root)
	return n
}

// identifiers lists every name mentioned under a node.
func identifiers(n *node) []string { return addIdentifiers(nil, n) }

// addIdentifiers adds the names under a node to a list, so that a tree needs only the one.
func addIdentifiers(out []string, n *node) []string {
	if n.kind == kIdentifier {
		out = append(out, n.text)
	}
	for _, k := range n.kids {
		out = addIdentifiers(out, k)
	}
	return out
}

// unparen strips parentheses.
func unparen(n *node) *node {
	for n.kind == kParen {
		n = n.kids[0]
	}
	return n
}

// stageFn reports what can be a step of a pipeline: a function written there, or a
// top-level one passed by name.
func (e *emitter) stageFn(n *node) bool {
	if literalFn(n) {
		return true
	}
	return e.namedFn(n, 1)
}

// namedFn reports a top-level function of that many parameters, which a loop can call directly.
func (e *emitter) namedFn(n *node, arity int) bool {
	if n.kind != kIdentifier || e.names.functions[n.text] == nil || e.names.local[n.text] {
		return false
	}
	a := parts(e.names.functions[n.text])
	return len(a.params) == arity && len(a.typeParams) == 0
}

// counts reports `range(a, b)`: walked in a loop, it need never be built.
func (e *emitter) counts(n *node) bool {
	return n.kind == kCall && n.kids[0].kind == kIdentifier && n.kids[0].text == "range" && e.env["range"] == nil
}

// literalFn reports an arrow with an expression body, which can be written straight into a loop.
func literalFn(n *node) bool {
	return n.kind == kArrowFn && parts(n).body.kind != kBlock
}

// listStage recognises `xs.map(f)`, `xs.filter(f)` and `xs.enumerate()` on a list.
func (e *emitter) listStage(n *node) (recv *node, kind string, fn *node, ok bool) {
	recv, kind, args, ok := isCall(n, "map", "filter", "enumerate", "flatMap", "takeWhile", "take", "drop")
	if !ok || e.checked(recv).K != tList {
		return nil, "", nil, false
	}
	switch {
	case kind == "enumerate" && len(args) == 0:
		return recv, kind, nil, true
	case (kind == "take" || kind == "drop") && len(args) == 1 && !hasStep(args[0]):
		return recv, kind, args[0], true // fn is how many
	case kind != "enumerate" && kind != "take" && kind != "drop" && len(args) == 1 && e.stageFn(args[0]):
		return recv, kind, args[0], true
	}
	return nil, "", nil, false
}

// inlinable reports a call of a top-level function whose whole body is more of the pipeline.
func (e *emitter) inlinable(n *node, seen []inlined) (string, *node, []*node, bool) {
	if n.kind != kCall || n.kids[0].kind != kIdentifier {
		return "", nil, nil, false
	}
	name := n.kids[0].text
	fn := e.names.functions[name]
	if fn == nil || e.names.local[name] || len(seen) >= 6 {
		return "", nil, nil, false
	}
	for _, c := range seen {
		if c.name == name { // recursive
			return "", nil, nil, false
		}
	}
	a := parts(fn)
	body := unparen(a.body)
	args := callArgs(n)
	if len(a.typeParams) > 0 || len(args) != len(a.params) || body.kind != kCall {
		return "", nil, nil, false
	}
	if _, _, _, ok := e.listStage(body); !ok {
		if _, _, _, ok := e.inlinable(body, append(seen, inlined{name: name})); !ok {
			return "", nil, nil, false
		}
	}
	params := map[string]bool{}
	for _, p := range a.params {
		if p.kids[0].kind != kIdentifier || len(p.kids) < 2 {
			return "", nil, nil, false
		}
		params[p.kids[0].text] = true
	}
	// what the body shares with the program must not be hidden by a local where it goes
	for _, id := range free(a.body, params) {
		if e.names.local[id] {
			return "", nil, nil, false
		}
	}
	return name, fn, args, true
}

// ---- a list that is named only to be read once ----
//
// `const doubled = xs.map(f); return doubled.filter(g).sum();` is the chain written in two
// lines. Where the name is read once, by the next statement, and that read is certain to
// happen and happens once, the value is put where the name was, and the pipeline is one loop.
// Values are never changed, so nothing can tell the difference.
func (e *emitter) joinSteps(n *node) {
	for _, k := range n.kids {
		e.joinSteps(k)
	}
	if n.kind != kBlock {
		return
	}
	for i := 0; i+1 < len(n.kids); i++ {
		name, value, ok := e.namedPipeline(n.kids[i])
		if !ok {
			continue
		}
		uses := 0
		for _, later := range n.kids[i+1:] {
			for _, id := range identifiers(later) {
				if id == name {
					uses++
				}
			}
		}
		if uses != 1 || !soleRead(n.kids[i+1], name, value) {
			continue
		}
		n.kids = slices.Delete(n.kids, i, i+1)
		i--
	}
}

// namedPipeline reports `const x = xs.map(f)` and the like, with no type written on it.
func (e *emitter) namedPipeline(s *node) (string, *node, bool) {
	if s.kind != kVarStmt {
		return "", nil, false
	}
	d := s.child(kVarDeclList).child(kVarDecl)
	if len(d.kids) < 2 || d.kids[0].kind != kIdentifier || slices.ContainsFunc(d.kids, func(k *node) bool { return slices.Contains(typeNodes, k.kind) }) {
		return "", nil, false
	}
	value := d.kids[len(d.kids)-1]
	if _, _, _, ok := e.listStage(unparen(value)); !ok {
		return "", nil, false
	}
	return d.kids[0].text, value, true
}

// consumers read a list from the front, once.
var consumers = map[string]bool{"map": true, "filter": true, "fold": true, "len": true, "count": true, "sum": true, "join": true,
	"find": true, "any": true, "all": true, "flatMap": true, "takeWhile": true, "take": true, "drop": true,
	"maximum": true, "minimum": true, "partition": true, "zip": true, "enumerate": true}

// earlyConsumers may stop before visiting every element of their input list, so inlining
// an eager `const tmp = xs.map(f)` into them would suppress traps in later elements (C15).
var earlyConsumers = map[string]bool{"find": true, "any": true, "all": true, "take": true, "takeWhile": true}

// soleRead puts value in place of name where the statement is bound to read it exactly once:
// not inside a function, an arm of a conditional, the right of `&&`/`||`, or `.orElse(...)`
// fallback, and not into an early-stopping consumer if `value` could trap (C15).
func soleRead(statement *node, name string, value *node) bool {
	// the statement itself may be a step: what it runs is worked out first
	outer := statement
	for outer.kind == kVarStmt || outer.kind == kExprStmt || outer.kind == kReturn {
		switch {
		case outer.kind == kVarStmt:
			d := outer.child(kVarDeclList).child(kVarDecl)
			outer = d.kids[len(d.kids)-1]
		case len(outer.kids) == 1:
			outer = outer.kids[0]
		default:
			return false
		}
	}
	if outer.kind == kYield && len(outer.kids) > 0 {
		outer = outer.kids[len(outer.kids)-1]
	}
	valueTrapFree := exprTrapFree(value)
	var found func(n *node) bool
	found = func(n *node) bool {
		switch n.kind {
		case kArrowFn, kFunctionExpr, kYield:
			return false
		}
		if n.kind == kPropAccess && n.kids[0].kind == kIdentifier && n.kids[0].text == name &&
			consumers[n.kids[1].text] && n.parent.kind == kCall {
			if earlyConsumers[n.kids[1].text] && !valueTrapFree {
				return false // C15: preserve eager traps before early-stopping consumer
			}
			value.parent = n
			n.kids[0] = value
			return true
		}
		for i, k := range n.kids {
			if n.kind == kConditional && i > 0 || n.kind == kBinary && i == 2 && (n.kids[1].kind == kAndAnd || n.kids[1].kind == kOrOr) {
				continue
			}
			// C15: .orElse(fallback) evaluates fallback lazily; do not sink an eager step into it.
			if n.kind == kCall && i > 0 {
				if _, _, args, ok := isCall(n, "orElse"); ok && len(args) == 1 && args[0] == k {
					continue
				}
			}
			if found(k) {
				return true
			}
		}
		return false
	}
	if hasStep(outer) {
		return false
	}
	return found(outer)
}

// exprTrapFree conservatively reports whether evaluating n cannot trigger a runtime trap
// (integer overflow, division by zero, out-of-bounds `.at()`, or arbitrary user call) (C15).
func exprTrapFree(n *node) bool {
	if n == nil {
		return true
	}
	switch n.kind {
	case kNumber, kString, kPlainText, kTrue, kFalse, kIdentifier:
		return true
	case kParen:
		return exprTrapFree(n.kids[0])
	case kPropAccess:
		return exprTrapFree(n.kids[0])
	case kObjectLit:
		for _, k := range n.kids {
			if k.kind == kPropAssign && !exprTrapFree(k.kids[len(k.kids)-1]) {
				return false
			}
		}
		return true
	case kPrefixUnary:
		return n.op == kNot && exprTrapFree(n.kids[0])
	case kBinary:
		switch n.kids[1].kind {
		case kEquals3, kNotEq3, kLess, kGreater, kLessEq, kGreaterEq, kAndAnd, kOrOr:
			return exprTrapFree(n.kids[0]) && exprTrapFree(n.kids[2])
		}
		return false // +, -, *, /, % on integers can overflow or divide by zero
	case kConditional:
		return exprTrapFree(n.kids[0]) && exprTrapFree(n.kids[2]) && exprTrapFree(n.kids[4])
	case kArrowFn:
		return true // constructing a closure value itself never traps
	case kCall:
		// Pure non-trapping list/dict/option/result operations whose arguments/callbacks are trap-free.
		if recv, _, args, ok := isCall(n, "len", "size", "get", "contains", "set", "append", "swap", "reverse", "take", "drop", "filter", "map", "orElse"); ok {
			if !exprTrapFree(recv) {
				return false
			}
			for _, a := range args {
				if a.kind == kArrowFn {
					if !exprTrapFree(parts(a).body) {
						return false
					}
				} else if !exprTrapFree(a) {
					return false
				}
			}
			return true
		}
		return false
	}
	return false
}

// hasStep reports a `yield*` in the expression itself, which fusion must not move.
func hasStep(n *node) bool {
	return n.kind == kYield || n.kind != kArrowFn && n.kind != kFunctionExpr && slices.ContainsFunc(n.kids, hasStep)
}

// pipelineOf follows n back to where its items come from. used holds every name mentioned by
// what will run after it, which an inlined function's parameters must not hide.
func (e *emitter) pipelineOf(n *node, used map[string]bool) pipeline {
	var p pipeline
	for {
		n = unparen(n)
		if recv, kind, fn, ok := e.listStage(n); ok {
			p.stages = append([]stage{{kind, fn, len(p.calls)}}, p.stages...)
			if fn != nil {
				for _, id := range identifiers(fn) {
					used[id] = true
				}
			}
			n = recv
			continue
		}
		name, fn, args, ok := e.inlinable(n, p.calls)
		if ok {
			for _, param := range parts(fn).params {
				ok = ok && !used[param.kids[0].text]
			}
		}
		if !ok {
			p.source = n
			return p
		}
		p.calls = append(p.calls, inlined{name, fn, args})
		n = parts(fn).body
	}
}

// terminal is what consumes the items.
type terminal struct {
	name string
	fn   *node // fold, count, find, any, all, partition
	init *node // fold, join
	at   *node // the whole expression
}

// early reports a terminal that may stop before the items run out.
func (t terminal) early() bool { return t.name == "find" || t.name == "any" || t.name == "all" }

// fuse writes the pipeline ending at t as one loop. It declines where a loop would save
// nothing: no list built only to be read, and no function called through a value per item.
func (e *emitter) fuse(object *node, t terminal, want *Type) (string, *Type, bool) {
	if !e.hoist {
		return "", nil, false
	}
	used := map[string]bool{}
	if t.fn != nil {
		for _, id := range identifiers(t.fn) {
			used[id] = true
		}
	}
	p := e.pipelineOf(object, used)
	// A chain that stops early does not work out the items it does not need: that is what it
	// means, not only how fast it is, so it is one loop with optimization off as well
	lazy := t.early() || t.name == "take" || t.name == "takeWhile" ||
		slices.ContainsFunc(p.stages, func(s stage) bool { return s.kind == "take" || s.kind == "takeWhile" })
	if !e.opt.loops && !(lazy && (len(p.stages) > 0 || e.counts(p.source))) {
		return "", nil, false
	}
	if e.checked(p.source).K != tList {
		return "", nil, false
	}
	// `take` and `drop` alone only move the ends of a list, which needs no loop
	produces := slices.ContainsFunc(p.stages, func(s stage) bool { return s.kind != "take" && s.kind != "drop" })
	direct := t.early() || t.name == "count" || t.name == "partition" || t.name == "flatMap"
	if !produces && !direct && !e.counts(p.source) && !e.zips(p.source) {
		return "", nil, false
	}
	switch t.name { // a step that ends the chain: collect what comes out of it
	case "flatMap", "takeWhile", "take", "drop":
		p.stages = append(p.stages, stage{t.name, t.fn, len(p.calls)})
		t.name = "collect"
	}
	result := e.temp()
	var out, acc *Type
	start := ""
	switch t.name {
	case "fold":
		if want.known() {
			acc = want
		} else if c := e.checked(t.at); c.known() {
			acc = c
		}
		start, out = e.value(t.init, acc) // in the caller's scope, before anything is bound
		initial := e.temp()
		e.line("%s := %s", initial, start)
		start = initial
	case "len", "count":
		out = intType
	case "sum":
		out = e.checked(t.at)
	case "any", "all":
		out = simple(tBool)
	case "join":
		out = simple(tString)
		separator, _ := e.value(t.init, out)
		kept := e.temp()
		e.line("%s := %s", kept, separator)
		start = kept
	}
	label := ""
	if t.early() || slices.ContainsFunc(p.stages, func(s stage) bool { return s.kind == "take" || s.kind == "takeWhile" }) {
		label = result + "__l"
	}
	outer := e.breaks
	e.breaks = label
	var item *Type
	code := e.capture(func() {
		item = e.emitPipeline(p, 0, result, t, out, want)
	})
	e.breaks = outer
	switch t.name {
	case "fold":
		e.line("var %s %s = %s", result, out, start)
	case "len", "count":
		e.line("var %s rt.Int", result)
	case "sum":
		if out.K == tFloat {
			e.line("var %s__s rt.FloatSum", result)
		} else {
			e.line("var %s__s, %s__w rt.Int", result, result) // the low half, and how often it wrapped
		}
	case "any":
		e.line("var %s bool", result)
	case "all":
		e.line("%s := true", result)
	case "find", "maximum", "minimum":
		out = of(tOption, item)
		e.line("var %s rt.Option[%s]", result, item)
	case "partition":
		e.line("var %s__y, %s__n []%s", result, result, item)
	case "join":
		e.line("var %s__b rt.Builder", result)
	default:
		out = of(tList, item)
		e.line("var %s []%s", result, item)
	}
	e.out.WriteString(replaceSentinels(code, map[string]string{"§sep§": start}))
	switch {
	case t.name == "join":
		e.line("%s := %s__b.String()", result, result)
	case t.name == "sum" && out.K == tFloat:
		e.line("%s := %s__s.Value()", result, result)
	case t.name == "sum":
		e.line("%s := rt.Total(%s__s, %s__w)", result, result, result)
	case t.name == "partition":
		list := of(tList, item)
		out = e.reg.record([]field{{"matching", list}, {"rest", list}}, nil)
		e.line("%s := %s{Matching: rt.ListOf(%s__y...), Rest: rt.ListOf(%s__n...)}", result, out, result, result)
	}
	if e.opt.report {
		var through []string
		for _, c := range p.calls {
			through = append(through, "`"+c.name+"`")
		}
		note := fmt.Sprintf("%s fused: %d steps into one loop with `%s`", e.where(t.at.pos), len(p.stages), t.name)
		if len(through) > 0 {
			note += ", through " + strings.Join(through, " and ")
		}
		e.notes = append(e.notes, note)
	}
	switch t.name {
	case "map", "filter", "collect":
		return "rt.ListOf(" + result + "...)", out, true
	}
	return result, out, true
}

// zips reports `a.zip(b)`: walked by index, the pairs need never be a list.
func (e *emitter) zips(n *node) bool {
	recv, _, args, ok := isCall(n, "zip")
	return ok && len(args) == 1 && e.checked(recv).K == tList
}

// emitPipeline opens a block for each inlined call, binding its parameters, and writes the
// loop inside the innermost. It returns the type of the items that reach the end.
func (e *emitter) emitPipeline(p pipeline, level int, result string, t terminal, out, want *Type) (item *Type) {
	if level < len(p.calls) {
		c := p.calls[level]
		params := parts(c.fn).params
		var temps []string
		var types []*Type
		e.line("{")
		for i, a := range c.args { // every argument before any parameter is named
			pt := e.annotation(params[i].kids[len(params[i].kids)-1])
			value, _ := e.value(a, pt)
			name := e.temp()
			e.line("%s := %s", name, value)
			temps, types = append(temps, name), append(types, pt)
		}
		e.scope(func() {
			for i, param := range params {
				name := param.kids[0].text
				e.env[name] = types[i]
				e.line("%s := %s\n_ = %s", ident(name), temps[i], ident(name))
			}
			item = e.emitPipeline(p, level+1, result, t, out, want)
		})
		e.line("}")
		return item
	}
	e.line("{")
	e.scope(func() {
		// the source: a list, or two walked together by index
		var list, header, count string
		first := ""
		if recv, _, args, ok := isCall(p.source, "zip"); ok && e.zips(p.source) {
			one, ot := e.expr(recv, nil)
			a := e.temp()
			e.line("%s := %s", a, one)
			other, bt := e.expr(args[0], nil)
			b, n, i := e.temp(), e.temp(), e.temp()
			e.line("%s := %s\n%s := min(len(%s.Items), len(%s.Items))", b, other, n, a, b)
			item = e.reg.record([]field{{"first", ot.elem()}, {"second", bt.elem()}}, nil)
			first, count = "v0__"+n, n
			header = fmt.Sprintf("for %s := range %s {\n%s := %s{First: %s.Items[%s], Second: %s.Items[%s]}\n", i, n, first, item, a, i, b, i)
		} else if !e.opt.refine && e.counts(p.source) && len(callArgs(p.source)) == 2 {
			args := callArgs(p.source)
			// the second stage walks a range as a counter; without it that is done here, so a
			// range that is only walked is never built at any level
			from, _ := e.value(args[0], intType)
			to, _ := e.value(args[1], intType)
			item = intType
			first, count = "v0__"+e.temp(), "0"
			header = fmt.Sprintf("for %s, end__ := rt.Int(%s), rt.Int(%s); %s < end__; %s++ {\n", first, from, to, first, first)
		} else {
			source, st := e.expr(p.source, nil)
			list = e.temp()
			e.line("%s := %s", list, source)
			item = st.elem()
			first, count = "v0__"+list, "len("+list+".Items)"
			header = fmt.Sprintf("for _, %s := range %s.Items {\n", first, list)
		}
		current := first
		var counters []string // declared before the loop, stepped inside it
		limits := map[int][2]string{}
		for at, s := range p.stages {
			if s.kind == "take" || s.kind == "drop" {
				n, _ := e.value(s.fn, intType)
				limit, counted := e.temp(), e.temp()
				e.line("%s := %s", limit, n)
				limits[at], counters = [2]string{counted, limit}, append(counters, counted)
			}
		}
		// a `take` that is full wants no further item, so none is worked out: asked at the top of
		// every loop whose items reach it
		full := func(after int) {
			for at, s := range p.stages {
				if s.kind == "take" && at > after {
					e.line("if %s >= %s {\nbreak %s\n}", limits[at][0], limits[at][1], e.breaks)
				}
			}
		}
		top := e.capture(func() { full(-1) })
		opened := 0 // loops that `flatMap` opened inside this one
		body := e.capture(func() {
			for at, s := range p.stages {
				switch s.kind {
				case "enumerate":
					current, item = e.number(current, item, &counters)
				case "take":
					l := limits[at]
					e.line("_ = %s\nif %s >= %s {\nbreak %s\n}\n%s++", current, l[0], l[1], e.breaks, l[0])
				case "drop":
					l := limits[at]
					e.line("_ = %s\nif %s < %s {\n%s++\ncontinue\n}", current, l[0], l[1], l[0])
				case "flatMap":
					current, item = e.flatten(s.fn, current, item)
					opened++
					full(at)
				default:
					current, item = e.stage(s, current, item)
				}
			}
			item = e.finish(t, current, item, result, out, want)
			for range opened {
				e.line("}")
			}
		})
		for _, c := range counters {
			e.line("var %s rt.Int", c)
		}
		// where no more items come out than go in, and all go through, the list is sized
		stops := slices.ContainsFunc(p.stages, func(s stage) bool { return s.kind == "take" || s.kind == "takeWhile" })
		if (t.name == "map" || t.name == "filter" || t.name == "collect") && !stops {
			e.line("%s = make([]%s, 0, %s)", result, item, count)
		}
		if e.breaks != "" {
			e.line("%s:", e.breaks)
		}
		e.line("%s%s%s}", header, top, body)
	})
	e.line("}")
	return item
}

// flatten writes `flatMap` inside the fused loop: a loop over what the function gives, which the
// rest of the pipeline then runs inside. A list written out there is an array on the stack.
func (e *emitter) flatten(fn *node, current string, t *Type) (string, *Type) {
	e.line("_ = %s", current)
	next := e.temp()
	var item *Type
	if fn.kind == kIdentifier {
		sig := e.tops[fn.text]
		held := e.temp()
		e.line("%s := %s(ctx__, %s)\nfor _, %s := range %s.Items {", held, ident(fn.text), e.coerce(current, t, sig.Args[0]), next, held)
		return next, sig.Ret.elem()
	}
	a := parts(fn)
	e.scope(func() {
		bind := ""
		if len(a.params) > 0 {
			bind = e.bindParam(a.params[0], current, t)
		}
		body := unparen(a.body)
		if body.kind == kCall && body.kids[0].kind == kIdentifier && body.kids[0].text == "list" && e.env["list"] == nil {
			item = e.checked(body).elem()
			var values []string
			pre := e.capture(func() {
				for _, x := range callArgs(body) {
					code, got := e.value(x, item)
					values = append(values, e.coerce(code, got, item))
				}
			})
			held := e.temp()
			e.line("var %s [%d]%s\n{\n%s%s%s = [%d]%s{%s}\n}\nfor _, %s := range %s {", held, len(values), item, bind, pre, held, len(values), item, strings.Join(values, ", "), next, held)
			return
		}
		var value string
		var got *Type
		pre := e.capture(func() { value, got = e.value(a.body, e.bodyType(a.body)) })
		item = got.elem()
		held := e.temp()
		e.line("var %s %s\n{\n%s%s%s = %s\n}\nfor _, %s := range %s.Items {", held, got, bind, pre, held, value, next, held)
	})
	return next, item
}

// number writes `enumerate` inside the fused loop: each item that gets this far is paired with
// how many came before it, and no list of pairs is built.
func (e *emitter) number(current string, t *Type, counters *[]string) (string, *Type) {
	r := e.reg.record([]field{{"index", intType}, {"item", t}}, nil)
	count, next := e.temp(), e.temp()
	*counters = append(*counters, count)
	e.line("_ = %s", current)
	e.line("%s := %s{Index: %s, Item: %s}\n%s++", next, r, count, current, count)
	return next, r
}

// stage writes one step that calls a function: `map` makes the next item, the others test it.
func (e *emitter) stage(s stage, current string, t *Type) (string, *Type) {
	e.line("_ = %s", current)
	test := func(cond string) string {
		switch s.kind {
		case "takeWhile":
			return fmt.Sprintf("if !(%s) {\nbreak %s\n}\n", cond, e.breaks)
		case "reject": // for `all`: go on only past what fails
			return fmt.Sprintf("if %s {\ncontinue\n}\n", cond)
		}
		return fmt.Sprintf("if !(%s) {\ncontinue\n}\n", cond)
	}
	if s.fn.kind == kIdentifier { // a named function: the step is a call
		sig := e.tops[s.fn.text]
		call := ident(s.fn.text) + "(ctx__, " + e.coerce(current, t, sig.Args[0]) + ")"
		if s.kind == "map" {
			next := e.temp()
			e.line("%s := %s", next, call)
			return next, sig.Ret
		}
		e.out.WriteString(test(call))
		return current, t
	}
	a := parts(s.fn)
	next := e.temp()
	var out *Type
	var written string
	e.scope(func() {
		bind := ""
		if len(a.params) > 0 {
			bind = e.bindParam(a.params[0], current, t)
		}
		if s.kind == "map" {
			var value string
			pre := e.capture(func() { value, out = e.value(a.body, e.bodyType(a.body)) })
			written = fmt.Sprintf("{\n%s%s%s = %s\n}\n", bind, pre, next, value)
			return
		}
		out = t
		var cond string
		pre := e.capture(func() { cond, _ = e.expr(a.body, simple(tBool)) })
		written = fmt.Sprintf("{\n%s%s%s}\n", bind, pre, test(cond))
	})
	if s.kind != "map" {
		e.out.WriteString(written)
		return current, out
	}
	e.line("var %s %s", next, out)
	e.out.WriteString(written)
	return next, out
}

// finish writes what ends a fused loop: collect, sum, count, fold, find and the rest.
func (e *emitter) finish(t terminal, current string, item *Type, result string, out, want *Type) *Type {
	switch t.name {
	case "map", "filter":
		current, item = e.stage(stage{t.name, t.fn, 0}, current, item)
		e.line("%s = append(%s, %s)", result, result, current)
	case "collect":
		e.line("%s = append(%s, %s)", result, result, current)
	case "find":
		current, item = e.stage(stage{"filter", t.fn, 0}, current, item)
		e.line("%s = rt.Some(%s)\nbreak %s", result, current, e.breaks)
	case "any", "all":
		kind := map[string]string{"any": "filter", "all": "reject"}[t.name]
		current, item = e.stage(stage{kind, t.fn, 0}, current, item)
		e.line("_ = %s\n%s = %v\nbreak %s", current, result, t.name == "any", e.breaks)
	case "maximum", "minimum":
		pick := map[string]string{"maximum": "max", "minimum": "min"}[t.name]
		e.line("if %s.Some {\n%s.Value = %s(%s.Value, %s)\n} else {\n%s = rt.Some(%s)\n}", result, result, pick, result, current, result, current)
	case "partition":
		e.line("_ = %s", current)
		e.stageSplit(t.fn, current, item, result)
	case "len":
		e.line("%s++\n_ = %s", result, current)
	case "count":
		current, _ = e.stage(stage{"filter", t.fn, 0}, current, item)
		e.line("%s++\n_ = %s", result, current)
	case "sum":
		if out.K == tFloat {
			e.line("%s__s.Add(%s)", result, current)
			break
		}
		// an exact total, as the kernel's: a wrap is counted, and only the whole may not fit
		x, n, low := result+"__x", result+"__n", result+"__s"
		e.line("{\n%s := %s\n%s := %s + %s\nif (%s^%s)&(%s^%s) < 0 {\n%s__w += 1 | %s>>63\n}\n%s = %s\n}",
			x, current, n, low, x, low, n, x, n, result, x, low, n)
	case "join":
		e.line("%s__b.Join(§sep§, %s)", result, current)
	case "fold":
		if t.fn.kind == kIdentifier { // a named function: the step is a call
			sig := e.tops[t.fn.text]
			e.line("%s = %s(ctx__, %s, %s)", result, ident(t.fn.text), result, e.coerce(current, item, sig.Args[1]))
			break
		}
		a := parts(t.fn)
		e.scope(func() {
			bind := ""
			if len(a.params) > 0 {
				bind = e.bindParam(a.params[0], result, out)
			}
			if len(a.params) > 1 {
				bind += e.bindParam(a.params[1], current, item)
			}
			body := e.capture(func() { e.into(a.body, out, dest{assign: result}) })
			e.line("{\n%s%s_ = %s\n}", bind, body, current)
		})
	}
	return item
}

// free lists the names an expression takes from around it: not those it binds itself, and
// not the names of properties.
func free(n *node, bound map[string]bool) (out []string) {
	switch n.kind {
	case kIdentifier:
		if !bound[n.text] {
			out = append(out, n.text)
		}
		return out
	case kPropAccess:
		return free(n.kids[0], bound)
	case kPropAssign:
		return free(n.kids[len(n.kids)-1], bound)
	case kArrowFn:
		a := parts(n)
		inner := maps.Clone(bound)
		for _, p := range a.params {
			for _, name := range identifiers(p.kids[0]) {
				inner[name] = true
			}
		}
		return free(a.body, inner)
	case kBlock:
		inner := maps.Clone(bound)
		for _, s := range n.kids {
			if s.kind == kVarStmt {
				d := s.child(kVarDeclList).child(kVarDecl)
				out = append(out, free(d.kids[len(d.kids)-1], inner)...)
				for _, name := range identifiers(d.kids[0]) {
					inner[name] = true
				}
				continue
			}
			out = append(out, free(s, inner)...)
		}
		return out
	}
	for _, k := range n.kids {
		out = append(out, free(k, bound)...)
	}
	return out
}

// stageSplit writes `partition`: each item goes to one list or the other.
func (e *emitter) stageSplit(fn *node, current string, t *Type, result string) {
	either := func(cond string) string {
		return fmt.Sprintf("if %s {\n%s__y = append(%s__y, %s)\n} else {\n%s__n = append(%s__n, %s)\n}\n", cond, result, result, current, result, result, current)
	}
	if fn.kind == kIdentifier {
		sig := e.tops[fn.text]
		e.out.WriteString(either(ident(fn.text) + "(ctx__, " + e.coerce(current, t, sig.Args[0]) + ")"))
		return
	}
	a := parts(fn)
	var written string
	e.scope(func() {
		bind := ""
		if len(a.params) > 0 {
			bind = e.bindParam(a.params[0], current, t)
		}
		var cond string
		pre := e.capture(func() { cond, _ = e.expr(a.body, simple(tBool)) })
		written = fmt.Sprintf("{\n%s%s%s}\n", bind, pre, either(cond))
	})
	e.out.WriteString(written)
}
