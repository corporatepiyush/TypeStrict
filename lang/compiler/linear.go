// Two promises a program can ask for in a type and have checked:
// `Once<T>`, a value used exactly once on every path, and `Total<R>`, a function that
// always finishes.
package main

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// ---- used exactly once ----

// typeText is a node's checked type as text.
func (c *ruleChecker) typeText(n *node) string { return c.typeString(c.typeOf(n).ID) }

// once checks every binding of a `Once<T>` and that such a value is never stored.
func (c *ruleChecker) once(n *node) {
	if slices.Contains(typeNodes, n.kind) {
		return
	}
	if n.kind == kCall || n.kind == kConditional || n.kind == kIdentifier && isReference(n) {
		switch s := c.unaliased(c.typeText(n)); {
		case strings.HasPrefix(s, "Once<"):
			c.handedOn(n)
		case n.kind != kIdentifier && strings.Contains(s, "Once<") && !strings.Contains(s, "=>"):
			c.fail(n, "a `Once` value cannot be stored: this is `%s`", s)
		}
	}
	switch n.kind {
	case kObjectLit:
		if s := c.unaliased(c.typeText(n)); strings.Contains(s, "Once<") {
			c.fail(n, "a `Once` value cannot be stored: this is `%s`", s)
		}
	case kArrowFn, kFunctionExpr:
		body := n.kids[len(n.kids)-1]
		for _, p := range n.kids {
			if p.kind == kParameter && p.kids[0].kind == kIdentifier && strings.HasPrefix(c.unaliased(c.typeText(p.kids[0])), "Once<") {
				c.exactlyOnce(p.kids[0], []*node{body})
			}
		}
		if body.kind == kBlock {
			for i, s := range body.kids {
				if s.kind != kVarStmt {
					continue
				}
				name := s.child(kVarDeclList).child(kVarDecl).kids[0]
				if name.kind == kIdentifier && strings.HasPrefix(c.unaliased(c.typeText(name)), "Once<") {
					c.exactlyOnce(name, body.kids[i+1:])
				}
			}
		}
	}
	for _, k := range n.kids {
		c.once(k)
	}
}

// handedOn allows a `Once` value to go only where it stays counted: to `take`, to a new
// name, to a parameter declared `Once` of a named function, or out as a `Once` result.
func (c *ruleChecker) handedOn(n *node) {
	at, up := n, n.parent
	for up.kind == kParen {
		at, up = up, up.parent
	}
	switch up.kind {
	case kPropAccess:
		if up.kids[0] == at && up.kids[1].text == "take" {
			return
		}
	case kVarDecl:
		if up.parent.parent.parent.kind != kSourceFile {
			return
		}
	case kConditional:
		if up.kids[0] != at {
			return // the conditional is itself a `Once` value, and is checked
		}
	case kReturn, kArrowFn:
		fn := up
		// C14.1: guard fn != nil so a `return` inside `Do(function* () { ... })` never SIGSEGVs!
		for fn != nil && fn.kind != kArrowFn && fn.kind != kFunctionExpr {
			fn = fn.parent
		}
		if fn != nil && fn.kind == kArrowFn {
			if result := parts(fn).result; result != nil && strings.HasPrefix(c.unaliased(strings.TrimSpace(c.sourceOf(result))), "Once<") {
				return
			}
		}
	case kCall:
		callee := up.kids[0]
		position := slices.Index(callArgs(up), at)
		// C10: ensure callee is NOT shadowed by a local parameter/variable before matching a top-level Once-taking fn!
		shadowed := false
		if callee.kind == kIdentifier {
			for anc := up.parent; anc != nil; anc = anc.parent {
				if isFunction(anc) && binds(anc, callee.text) {
					shadowed = true
					break
				}
			}
		}
		if !shadowed {
			for _, s := range c.tree.root.kids {
				if s.kind != kVarStmt || callee.kind != kIdentifier || position < 0 {
					continue
				}
				d := s.child(kVarDeclList).child(kVarDecl)
				if fn := d.kids[len(d.kids)-1]; d.kids[0].text == callee.text && fn.kind == kArrowFn {
					params := parts(fn).params
					if position < len(params) && strings.HasPrefix(c.unaliased(strings.TrimSpace(c.sourceOf(params[position].kids[len(params[position].kids)-1]))), "Once<") {
						return
					}
				}
			}
		}
	}
	c.fail(n, "a `Once` value may only be taken, or passed where a `Once` is declared")
}

// exactlyOnce enforces `Once<T>`: a value such as a handle that must be used once on every path.
func (c *ruleChecker) exactlyOnce(name *node, scope []*node) {
	// C10: a `Once` value live across a `yield*` in a `Do`-block may be dropped (on none/err)
	// or consumed multiple times (in listMonad), so forbid any `yield*` between binding and use.
	seenYield := false
	total := 0
	for _, s := range scope {
		u := c.uses(s, name.text)
		if seenYield && u > 0 {
			c.fail(name, "`%s` is a `Once` value and cannot cross a `yield*` step", name.text)
			return
		}
		total += u
		if hasStep(s) {
			seenYield = true
		}
	}
	if total != 1 {
		c.fail(name, "`%s` must be used exactly once, and is used %d times", name.text, total)
	}
}

// uses counts how often a path through n reads name. Branches must agree.
func (c *ruleChecker) uses(n *node, name string) int {
	if slices.Contains(typeNodes, n.kind) {
		return 0
	}
	agree := func(at *node, branches []*node) int {
		first := c.uses(branches[0], name)
		for _, b := range branches[1:] {
			if c.uses(b, name) != first {
				c.fail(at, "every branch must use `%s` the same number of times", name)
				break
			}
		}
		return first
	}
	switch n.kind {
	case kIdentifier:
		if n.text == name && isReference(n) {
			return 1
		}
		return 0
	case kConditional:
		return c.uses(n.kids[0], name) + agree(n, []*node{n.kids[2], n.kids[4]})
	case kArrowFn, kFunctionExpr:
		if c.mentions(n.kids[len(n.kids)-1], name) && !binds(n, name) {
			c.fail(n, "a function cannot capture the `Once` value `%s`: it might run twice, or never", name)
		}
		return 0
	case kBinary:
		if op := n.kids[1].kind; (op == kAndAnd || op == kOrOr) && c.mentions(n.kids[2], name) {
			c.fail(n, "`%s` would be used only sometimes here", name)
		}
	case kCall:
		if callee := n.kids[0]; callee.kind == kIdentifier && callee.text == "match" {
			args := callArgs(n)
			var bodies []*node
			for _, arm := range args[1].kids {
				fn := arm.kids[len(arm.kids)-1]
				// C14.2: guard named handler functions (which have no kids); C10: skip arm body if
				// the arm parameter shadows the outer `Once` variable `name`!
				if fn.kind == kArrowFn && len(fn.kids) > 0 {
					if binds(fn, name) {
						bodies = append(bodies, &node{kind: kBlock}) // shadowed: 0 uses of outer `name`
					} else {
						bodies = append(bodies, fn.kids[len(fn.kids)-1])
					}
				} else {
					bodies = append(bodies, fn)
				}
			}
			return c.uses(args[0], name) + agree(n, bodies)
		}
	}
	total := 0
	for _, k := range n.kids {
		total += c.uses(k, name)
	}
	return total
}

// mentions reports a use of a variable anywhere under a node.
func (c *ruleChecker) mentions(n *node, name string) bool {
	if n.kind == kIdentifier {
		return n.text == name && isReference(n)
	}
	return !slices.Contains(typeNodes, n.kind) && slices.ContainsFunc(n.kids, func(k *node) bool { return c.mentions(k, name) })
}

// ---- termination ----

// termination proves that functions marked total always finish, by finding an argument that shrinks.
type termination struct {
	*ruleChecker
	functions map[string]*node // top-level arrows
	total     map[string]bool  // those that promise to finish
	constants map[string]*node // other top-level values
}

// totals checks every function that promises to finish.
func (c *ruleChecker) totals() {
	t := &termination{c, map[string]*node{}, map[string]bool{}, map[string]*node{}}
	for _, s := range c.tree.root.kids {
		if s.kind != kVarStmt {
			continue
		}
		d := s.child(kVarDeclList).child(kVarDecl)
		fn := d.kids[len(d.kids)-1]
		if fn.kind != kArrowFn {
			t.constants[d.kids[0].text] = d
			if d.kids[0].text != "main" && strings.HasPrefix(c.unaliased(c.typeText(d.kids[0])), "Once<") {
				c.fail(d, "a `Once` value cannot be a top-level constant: every function could use it")
			}
			continue
		}
		t.functions[d.kids[0].text] = fn
		// C10: inspect the decoded AST kTypeRef identifier (`Total`) instead of raw sourceOf
		// so Unicode escapes like `\u0054otal<Int>` can never bypass termination checking!
		if result := parts(fn).result; result != nil && result.kind == kTypeRef && len(result.kids) > 0 && result.kids[0].kind == kIdentifier && result.kids[0].text == "Total" {
			t.total[d.kids[0].text] = true
		}
	}
	for name := range t.total {
		t.check(name)
	}
}

// holdsDictionary is a type a value of which runs functions that no other rule looks into: a
// dictionary's fields are declared in the library. (`C10`: includes Eq, Ord, Show dictionaries too!)
var holdsDictionary = regexp.MustCompile(`\b(Monad|Functor|Eq|Ord|Show)<`)

// calls lists the top-level functions a body refers to, those a dictionary it names holds
// among them: they run when a step of its monad does.
func (t *termination) calls(n *node, out map[string]*node) { t.refers(n, out, map[string]bool{}) }

// refers is calls, going into each dictionary once.
func (t *termination) refers(n *node, out map[string]*node, entered map[string]bool) {
	if slices.Contains(typeNodes, n.kind) {
		return
	}
	if n.kind == kIdentifier && isReference(n) && t.functions[n.text] != nil {
		out[n.text] = n
	}
	if d := t.constants[n.text]; n.kind == kIdentifier && d != nil && isReference(n) && !entered[n.text] && holdsDictionary.MatchString(t.typeText(d.kids[0])) {
		entered[n.text] = true
		t.refers(d.kids[len(d.kids)-1], out, entered)
	}
	for _, k := range n.kids {
		t.refers(k, out, entered)
	}
}

// reachable lists every function a function can reach, itself only if it calls itself.
func (t *termination) reachable(from string) map[string]*node {
	out := map[string]*node{}
	todo := []string{from}
	for len(todo) > 0 {
		refs := map[string]*node{}
		t.calls(t.functions[todo[0]], refs)
		todo = todo[1:]
		for _, to := range sortedKeys(refs) {
			if out[to] == nil {
				out[to] = refs[to]
				todo = append(todo, to)
			}
		}
	}
	return out
}

// check verifies one such function and everything it calls.
func (t *termination) check(name string) {
	// Every other function it can reach must finish too: marked so, or not recursive; and
	// none may lead back here, since recursion through two functions is not checked.
	reached := t.reachable(name)
	for _, to := range sortedKeys(reached) {
		if to == name {
			continue
		}
		again := t.reachable(to)
		if again[name] != nil {
			t.fail(reached[to], "`%s` promises to finish, but recursion through `%s` is not checked", name, to)
			return
		}
		if again[to] != nil && !t.total[to] {
			t.fail(reached[to], "`%s` promises to finish, but calls `%s`, which is recursive and does not", name, to)
			return
		}
	}

	// A function held in a constant could be anything, so it cannot be relied on.
	bodies := []string{name}
	for to := range reached {
		bodies = append(bodies, to)
	}
	slices.Sort(bodies)
	for _, from := range bodies {
		t.opaque(t.functions[from], name)
	}

	fn := t.functions[name]
	a := parts(fn)
	var recursive []*node
	var find func(n *node)
	find = func(n *node) {
		if slices.Contains(typeNodes, n.kind) {
			return
		}
		if n.kind == kIdentifier && n.text == name && isReference(n) {
			if n.parent.kind != kCall || n.parent.kids[0] != n {
				t.fail(n, "`%s` promises to finish, so it may only be called, not passed around", name)
				return
			}
			recursive = append(recursive, n.parent)
		}
		for _, k := range n.kids {
			find(k)
		}
	}
	find(a.body)
	if len(recursive) == 0 {
		return
	}
	for i, p := range a.params {
		if p.kids[0].kind != kIdentifier {
			continue
		}
		param := p.kids[0].text
		if !slices.ContainsFunc(recursive, func(call *node) bool {
			args := callArgs(call)
			return i >= len(args) || !(t.smaller(args[i], param) || t.countsDown(call, args[i], param))
		}) {
			return
		}
	}
	t.fail(recursive[0], "cannot see that `%s` finishes: no argument gets smaller in every recursive call (a part of a matched value, or `n - 1` after `n <= 0`)", name)
}

const (
	unrelated = iota
	whole     // the parameter itself, or a case of it
	part      // strictly inside it
)

// smaller reports that an expression is strictly inside the parameter.
func (t *termination) smaller(n *node, param string) bool { return t.size(n, param, 0) == part }

// size says how an argument compares with a parameter: smaller, same or unrelated.
func (t *termination) size(n *node, param string, depth int) int {
	if depth > 32 {
		return unrelated
	}
	switch n.kind {
	case kParen:
		return t.size(n.kids[0], param, depth+1)
	case kPropAccess:
		if t.size(n.kids[0], param, depth+1) != unrelated {
			return part
		}
	case kIdentifier:
		return t.origin(n, param, depth+1)
	}
	return unrelated
}

// origin finds where a name was bound and how it relates to the parameter.
func (t *termination) origin(n *node, param string, depth int) int {
	for up := n.parent; up != nil; up = up.parent {
		if !isFunction(up) {
			continue
		}
		body := up.kids[len(up.kids)-1]
		if body.kind == kBlock {
			for _, s := range body.kids {
				if s.kind == kVarStmt {
					if d := s.child(kVarDeclList).child(kVarDecl); d.kids[0].kind == kIdentifier && d.kids[0].text == n.text {
						return t.size(d.kids[len(d.kids)-1], param, depth)
					}
				}
			}
		}
		if !binds(up, n.text) {
			continue
		}
		// a parameter of the function being checked
		if up.parent.kind == kVarDecl && up.parent.parent.parent.parent.kind == kSourceFile {
			if n.text == param {
				return whole
			}
			return unrelated
		}
		// an arm of a match: the case is as big as what was matched, its fields are parts
		if prop := up.parent; prop.kind == kPropAssign && prop.parent.parent.kind == kCall && prop.parent.parent.kids[0].text == "match" {
			return t.field(up, n.text, t.size(callArgs(prop.parent.parent)[0], param, depth))
		}
		// an arm of a chain of patterns: as for a `match` arm
		if call := up.parent; call.kind == kCall && call.kids[0].kind == kPropAccess {
			if value := chosen(call.kids[0].kids[0]); value != nil && slices.Contains([]string{"case", "when", "else"}, call.kids[0].kids[1].text) {
				return t.field(up, n.text, t.size(value, param, depth))
			}
		}
		// a callback over a list that is a part: its items are parts
		if call := up.parent; call.kind == kCall && call.kids[0].kind == kPropAccess {
			method, receiver := call.kids[0].kids[1].text, call.kids[0].kids[0]
			position := slices.IndexFunc(up.kids, func(k *node) bool { return k.kind == kParameter && declares(k.kids[0], n.text) })
			items := map[string]int{"map": 0, "filter": 0, "flatMap": 0, "all": 0, "any": 0, "find": 0, "count": 0, "fold": 1}
			if at, ok := items[method]; ok && at == position && t.size(receiver, param, depth) == part {
				return part
			}
		}
		return unrelated
	}
	return unrelated
}

// countsDown accepts `n - k` in the branch where `n <= m` was false.
func (t *termination) countsDown(call, arg *node, param string) bool {
	literal := func(n *node) (int, bool) {
		if n.kind != kWhole {
			return 0, false
		}
		v, err := strconv.Atoi(strings.ReplaceAll(t.sourceOf(n), "_", ""))
		return v, err == nil
	}
	method := func(n *node, names ...string) (string, *node, bool) {
		if n.kind == kCall && n.kids[0].kind == kPropAccess {
			receiver, name := n.kids[0].kids[0], n.kids[0].kids[1].text
			if receiver.kind == kIdentifier && receiver.text == param && slices.Contains(names, name) && len(callArgs(n)) == 1 {
				return name, callArgs(n)[0], true
			}
		}
		return "", nil, false
	}
	_, step, ok := method(arg, "__sub")
	if !ok || t.origin(arg.kids[0].kids[0], param, 0) != whole {
		return false
	}
	if k, ok := literal(step); !ok || k < 1 {
		return false
	}
	for at, up := call, call.parent; up != nil; at, up = up, up.parent {
		if up.kind != kConditional || up.kids[4] != at {
			continue
		}
		if name, bound, ok := method(up.kids[0], "__le", "__lt"); ok {
			if m, ok := literal(bound); ok && (name == "__le" && m >= 0 || name == "__lt" && m >= 1) {
				return true
			}
		}
	}
	return false
}

// sortedKeys fixes the order of errors from one run to the next.
func sortedKeys(m map[string]*node) (out []string) {
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// opaque refuses a call, from a function that promises to finish, to a computed function
// or a local recursive arrow function (`C10`). Uses the whole-program `astIndex` receiver-type
// lookup instead of scanning the entire AST by bare property name (`O(N^2)` over-rejection fix).
func (t *termination) opaque(n *node, promised string) {
	if slices.Contains(typeNodes, n.kind) {
		return
	}
	// C10: reject locally defined recursive arrow functions inside a `Total<R>` function.
	if n.kind == kVarDecl && len(n.kids) >= 2 && n.kids[0].kind == kIdentifier {
		if rhs := n.kids[len(n.kids)-1]; rhs.kind == kArrowFn && n.parent != nil && n.parent.parent != nil && n.parent.parent.parent != t.tree.root {
			localName := n.kids[0].text
			if t.mentions(parts(rhs).body, localName) {
				t.fail(n, "`%s` promises to finish, but local function `%s` is recursive and not checked", promised, localName)
			}
		}
	}
	if n.kind == kCall && n.kids[0].kind == kPropAccess {
		recvType := t.typeText(n.kids[0].kids[0])
		field := n.kids[0].kids[1].text
		if t.ensureIndex().hasFuncField(recvType, field) {
			t.fail(n, "`%s` promises to finish, but the field `%s` holds a function that cannot be checked", promised, field)
		}
	}
	if n.kind == kIdentifier && isReference(n) && t.functions[n.text] == nil && t.constants[n.text] != nil &&
		strings.Contains(t.unaliased(t.typeText(n)), "=>") {
		t.fail(n, "`%s` promises to finish, but `%s` is a computed function that cannot be checked", promised, n.text)
	}
	for _, k := range n.kids {
		t.opaque(k, promised)
	}
}

// chosen finds the value at the bottom of a `match(v)` chain.
func chosen(n *node) *node {
	for n.kind == kCall {
		if n.kids[0].kind == kIdentifier {
			if n.kids[0].text == chainOpener {
				return callArgs(n)[0]
			}
			return nil
		}
		if n.kids[0].kind != kPropAccess {
			return nil
		}
		n = n.kids[0].kids[0]
	}
	return nil
}

// field is how a name bound by an arm relates to the parameter: taken out of the matched
// value by a pattern, it is strictly inside it.
func (t *termination) field(fn *node, name string, whole_ int) int {
	for _, p := range fn.kids {
		if p.kind == kParameter && patterned(p.kids[0]) && declares(p.kids[0], name) && whole_ != unrelated {
			return part
		}
	}
	return whole_
}

// unaliased expands type aliases (including generic aliases `Box<T> = Once<T>` and nested
// container aliases `List<Ticket>`) using the whole-program `astIndex` (`C10`, `C12`).
func (c *ruleChecker) unaliased(written string) string {
	return c.ensureIndex().expandAlias(written)
}
