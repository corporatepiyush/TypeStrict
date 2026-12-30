// Expressions and the library calls.
package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

var operators = map[int]string{kPlus: "+", kMinus: "-", kStar: "*", kSlash: "/", kLess: "<", kGreater: ">",
	kLessEq: "<=", kGreaterEq: ">=", kEquals3: "==", kNotEq3: "!=", kAndAnd: "&&", kOrOr: "||"}

// integral writes a constant that came out as a float in the integer form of what stands
// beside it. A float written with a point prints with one, and is left alone.
func integral(code string, beside *Type) string {
	number, ok := strings.CutPrefix(code, "float64(")
	number, closed := strings.CutSuffix(number, ")")
	if !ok || !closed || beside == nil || beside.K != tInt || strings.ContainsAny(number, ".eE()") {
		return code
	}
	name := beside.Name
	if name == "" {
		name = "Int"
	}
	return "rt." + name + "(" + number + ")"
}

// callArgs are a call's value arguments, without its type arguments.
func callArgs(n *node) []*node {
	return slices.DeleteFunc(slices.Clone(n.kids[1:]), func(a *node) bool { return slices.Contains(typeNodes, a.kind) })
}

// typeArgs are a call's explicit type arguments.
func typeArgs(n *node) []*node {
	return slices.DeleteFunc(slices.Clone(n.kids[1:]), func(a *node) bool { return !slices.Contains(typeNodes, a.kind) })
}

// expr returns Go code for a value, and its type. want is what the context expects.
func (e *emitter) expr(n *node, want *Type) (string, *Type) {
	outer := e.at
	e.at = n
	defer func() { e.at = outer }()
	switch n.kind {
	case kNumber:
		if n.text == "Infinity" { // how the checker writes a literal too large for a float
			return "rt.Infinity()", simple(tFloat)
		}
		return "float64(" + n.text + ")", simple(tFloat)
	case kString:
		return strconv.Quote(n.text), simple(tString)
	case kTemplate, kPlainText:
		return e.template(n)
	case kTrue:
		return "true", simple(tBool)
	case kFalse:
		return "false", simple(tBool)
	case kArrayLit:
		return e.tuple(n, want)
	case kElement:
		code, t := e.expr(n.kids[0], nil)
		at := n.kids[len(n.kids)-1]
		index := strings.TrimSpace(e.sourceOf(at))
		if fields, params, ok := e.shape(t); ok {
			if i := slices.IndexFunc(fields, func(f field) bool { return f.ts == index }); i >= 0 {
				return code + "." + exported(index), substitute(fields[i].typ, params, t.Args)
			}
		}
		return e.fail(n, "a tuple has no part %s", index)
	case kIdentifier:
		return e.identifier(n, want)
	case kParen:
		code, t := e.expr(n.kids[0], want)
		return "(" + code + ")", t
	case kWhole:
		return e.whole(n)
	case kYield: // already taken: see stepInside
		if v, ok := e.stepped[n]; ok {
			return v.code, v.t
		}
	case kPrefixUnary:
		code, t := e.expr(n.kids[0], nil)
		// plain tsc takes any value here, as JavaScript would
		if n.op == kNot {
			if t.known() && t.K != tBool && t.K != tNever {
				return e.fail(n, "`!` is for a boolean, not `%s`", e.typeString(e.typeOf(n.kids[0]).ID))
			}
			return "!" + code, t
		}
		if t.known() && t.K != tInt && t.K != tFloat && t.K != tNever {
			return e.fail(n, "`-` is for a number, not `%s`", e.typeString(e.typeOf(n.kids[0]).ID))
		}
		if strings.HasPrefix(code, "float64(") {
			code = "rt.Exact(" + code + ")" // Go has no negative zero among its constants
		}
		return "-" + code, t
	case kBinary:
		op, ok := operators[n.kids[1].kind]
		if !ok {
			break
		}
		left, lt := e.expr(n.kids[0], nil)
		if op == "&&" || op == "||" {
			// the right side may not run: nothing may be hoisted out of it
			saved := e.hoist
			e.hoist = false
			defer func() { e.hoist = saved }()
		}
		right, rt_ := e.expr(n.kids[2], lt)
		// a number written without a point beside an integer is one, whatever the checker's
		// literal type says: `d === 1` where `d` is `1 | 2 | 3`
		right = integral(right, lt)
		if l := integral(left, rt_); l != left {
			left, lt = l, rt_
		}
		if op == "/" {
			// Direct native float division when divisor is a finite non-zero literal and
			// numerator is not a compile-time float64 literal (avoids Go constant-overflow errors
			// while eliminating rt.Quotient calls in hot numeric code like math_cordic).
			if n.kids[2].kind == kNumber && !strings.HasPrefix(left, "float64(") {
				if v, err := strconv.ParseFloat(strings.ReplaceAll(n.kids[2].text, "_", ""), 64); err == nil && v != 0 && !math.IsNaN(v) && !math.IsInf(v, 0) {
					return "(" + left + " / " + right + ")", lt
				}
			}
			// floating division by zero is a value here, not a Go compile error
			return "rt.Quotient(" + left + ", " + right + ")", lt
		}
		// Go puts `==` and `<` on one level, TypeScript does not
		compares := op != "+" && op != "-" && op != "*" && op != "/" && op != "&&" && op != "||"
		if compares && n.kids[0].kind == kBinary {
			left = "(" + left + ")"
		}
		if compares && n.kids[2].kind == kBinary {
			right = "(" + right + ")"
		}
		if strings.HasPrefix(left, "float64(") && strings.HasPrefix(right, "float64(") {
			left = "rt.Exact(" + left + ")" // two literals: Go would work it out, and refuse an overflow
		}
		if op == "+" || op == "-" || op == "*" {
			return left + " " + op + " " + right, lt
		}
		return left + " " + op + " " + right, simple(tBool)
	case kConditional:
		t := e.choose(n, want)
		cond, _ := e.expr(n.kids[0], simple(tBool))
		return e.block(t, func() {
			e.line("if %s {", cond)
			e.scope(func() { e.into(n.kids[2], t, toReturn) })
			e.line("}")
			e.into(n.kids[4], t, toReturn)
		}), t
	case kCall:
		return e.call(n, want)
	case kPropAccess:
		return e.property(n, want)
	case kObjectLit:
		return e.object(n, want)
	case kArrowFn:
		var args []*Type
		var ret *Type
		if want != nil && want.K == tFunc {
			args, ret = want.Args, want.Ret
		}
		return e.lambda(n, args, ret)
	}
	return e.fail(n, "the compiler cannot yet translate this expression: `%s`", e.sourceOf(n))
}

var constants = map[string]struct {
	code string
	t    *Type
}{
	"unit":   {"rt.Unit{}", simple(tUnit)},
	"intOrd": {"rt.IntOrd", of(tOrd, named(tInt, "Int"))}, "textOrd": {"rt.TextOrd", of(tOrd, simple(tString))},
	"port":        {"rt.Port", of(tRefinement, named(tInt, "Int"))},
	"optionMonad": {"rt.OptionMonad{}", named(tOpaque, "OptionMonad")}, "listMonad": {"rt.ListMonad{}", named(tOpaque, "ListMonad")},
}

// identifier compiles a name, closing a top-level function over its context when used as a value.
func (e *emitter) identifier(n *node, want *Type) (string, *Type) {
	if _, bounded := e.kindFns[n.text]; bounded && e.env[n.text] == nil && want != nil && want.K == tFunc {
		return e.specialValue(n, want)
	}
	if t, ok := e.env[n.text]; ok {
		if generics := e.typeParams[t]; e.isTop(n.text) && len(generics) > 0 && want != nil && want.K == tFunc && len(want.Args) == len(t.Args) {
			// the type arguments are read off what it will be given, at any depth: `List<T>`
			bound := map[string]*Type{}
			for i, a := range t.Args {
				e.unify(a, want.Args[i], bound)
			}
			e.gives(n, n.text, generics, bound)
			var types []string
			for _, p := range written(generics, t) {
				if b := bound[p]; b != nil && b.known() && !hasParam(b) {
					types = append(types, b.String())
				}
			}
			if concrete := instantiate(t, bound); len(types) == len(written(generics, t)) && len(types) > 0 && !hasParam(concrete) {
				// a generic record it takes may be another Go type than the one it is given
				wanted := &Type{K: tFunc, Args: want.Args, Ret: concrete.Ret}
				return e.coerce(e.closure(n.text+"["+strings.Join(types, ", ")+"]", concrete), concrete, wanted), wanted
			}
		}
		if e.isTop(n.text) && len(e.typeParams[t]) == 0 { // as a value, it keeps this context
			return e.closure(n.text, t), t
		}
		if generics := e.typeParams[t]; e.isTop(n.text) && len(generics) > 0 {
			anys := make([]*Type, len(generics))
			for i := range anys {
				anys[i] = simple(tAny)
			}
			erased := *t
			erased.Args = nil
			for _, a := range t.Args {
				erased.Args = append(erased.Args, substitute(a, generics, anys))
			}
			erased.Ret = substitute(t.Ret, generics, anys)
			return e.closure(n.text+"["+strings.TrimSuffix(strings.Repeat("any, ", len(generics)), ", ")+"]", &erased), &erased
		}
		return ident(n.text), t
	}
	if c, ok := constants[n.text]; ok {
		return c.code, c.t
	}
	if e.natives.constants[n.text] {
		return "rt." + exported(n.text), e.need(n, e.checked(n))
	}
	if e.natives.functions[n.text] {
		// a library function as a value, as in `.map(utf8)`: written as the call it stands for
		if t := e.checked(n); t.K == tFunc && t.Ret != nil && t.Ret.known() && !hasParam(t) && !slices.ContainsFunc(t.Args, func(a *Type) bool { return !a.known() }) {
			var params, passed []string
			for i, a := range t.Args {
				params = append(params, fmt.Sprintf("a%d__ %s", i, a))
				passed = append(passed, fmt.Sprintf("a%d__", i))
			}
			return fmt.Sprintf("func(%s) %s { return rt.%s(%s) }", strings.Join(params, ", "), t.Ret, exported(n.text), strings.Join(passed, ", ")), t
		}
		return e.fail(n, "say what `%s` is applied to: write `(x) => %s(x)`", n.text, n.text)
	}
	if t := e.checked(n); t.K == tFunc {
		// a form the compiler writes out where it is called, so there is no function to hand on
		return e.fail(n, "`%s` cannot be passed on as it is; write a function that calls it, as in `(x) => %s(x)`", n.text, n.text)
	}
	return e.fail(n, "`%s` cannot be used as a value here", n.text)
}

// args compiles an argument list, each with the type its parameter expects.
func (e *emitter) args(nodes []*node, want ...*Type) string {
	var out []string
	for i, a := range nodes {
		var w *Type
		if i < len(want) {
			w = want[i]
		} else if len(want) > 0 {
			w = want[len(want)-1]
		}
		code, t := e.expr(a, w)
		e.at = a
		out = append(out, e.coerce(code, t, w))
	}
	return strings.Join(out, ", ")
}

// value emits one expression and adapts it to want.
func (e *emitter) value(n *node, want *Type) (string, *Type) {
	code, t := e.expr(n, want)
	if want.known() {
		return e.coerce(code, t, want), want
	}
	return code, t
}

// call compiles any call: a method, a library function, a `match` chain or the program's own function.
func (e *emitter) call(n *node, want *Type) (string, *Type) {
	callee, args := n.kids[0], callArgs(n)
	if callee.kind == kPropAccess {
		if whole, path, verb, ok := e.fieldCall(n); ok {
			return e.replace(n, verb, []*node{whole, path, args[0]}, want)
		}
		if value, arms, ok := chain(n); ok {
			return e.choose_(n, value, arms, want)
		}
		if _, _, _, open := isCall(n, "case", "when"); open && strings.HasPrefix(e.typeString(e.typeOf(n).ID), "Choosing<") {
			return e.fail(n, "a `match(v)` chain ends with `.end()` or `.else(...)`")
		}
		code, t := e.method(n, want)
		if hasAny(t) { // a function held in a record, over `any`: what it gave is known here
			if known := e.checked(n); known.known() && !hasAny(known) && !hasParam(known) {
				return e.coerce(code, t, known), known
			}
		}
		return code, t
	}
	if _, ok := e.kindFns[callee.text]; ok && callee.kind == kIdentifier && e.env[callee.text] == nil { // no local hides it
		return e.specialise(n, callee.text, args, want)
	}
	if t, user := e.env[callee.text]; user || callee.kind != kIdentifier {
		var fn string
		if callee.kind == kIdentifier {
			fn = ident(callee.text)
		} else {
			fn, t = e.expr(callee, nil)
		}
		if t.K != tFunc {
			return e.fail(n, "the compiler cannot tell which function `%s` is; call it by its name", e.sourceOf(callee))
		}
		ret := t.Ret
		top := callee.kind == kIdentifier && e.isTop(callee.text)
		if len(e.typeParams[t]) > 0 {
			return e.genericCall(n, fn, t, args, want, top)
		}
		passed := e.args(args, t.Args...)
		if top {
			passed = strings.TrimSuffix("ctx__, "+passed, ", ")
		}
		code := fn + "(" + passed + ")"
		// a function over `any` gives `any`: here it is known what it gave
		if hasAny(ret) {
			if known := e.checked(n); known.known() && !hasAny(known) && !hasParam(known) {
				return e.coerce(code, ret, known), known
			}
		}
		return code, ret
	}
	if callee.text == "match" {
		t := e.choose(n, want)
		return e.block(t, func() { e.match(n, t, toReturn) }), t
	}
	return e.library(n, callee.text, args, want)
}

// hasAny reports a type with a part that Go holds as `any`.
func hasAny(t *Type) bool {
	if t == nil {
		return false
	}
	return t.K == tAny || slices.ContainsFunc(t.Args, hasAny) || hasAny(t.Ret)
}

// hasParam reports a type that still mentions a type parameter.
func hasParam(t *Type) bool {
	if t == nil {
		return false
	}
	return t.K == tParam || slices.ContainsFunc(t.Args, hasParam) || hasParam(t.Ret)
}

var intType = named(tInt, "Int")

// ioOf returns the value type of an IO the node must have.
func (e *emitter) ioOf(n *node, want *Type) *Type {
	if want != nil && want.K == tIO && want.elem().known() {
		return want.elem()
	}
	t := e.checked(n)
	if t.K == tIO && t.elem().known() {
		return t.elem()
	}
	if t.K == tIO && t.elem().K == tNever {
		return simple(tUnit)
	}
	return simple(tUnknown)
}

// need insists a type is known, asking the programmer for an annotation when it is not.
func (e *emitter) need(n *node, t *Type) *Type {
	if !t.known() {
		e.fail(n, "cannot work out this type; add an annotation or a type argument")
		return simple(tUnit)
	}
	return t
}

// wrapped picks the element type of a constructor call: from context, a type argument, or the checker.
func (e *emitter) wrapped(n *node, want *Type, k kind) *Type {
	if want != nil && want.K == k && want.elem().known() {
		return want.elem()
	}
	t := e.checked(n)
	if t.K == k && t.elem().known() {
		return t.elem()
	}
	if s, ok := e.expected(n); ok {
		if c := e.resolve(s); c.K == k && c.elem().known() {
			return c.elem()
		}
	}
	return simple(tUnknown)
}

// library compiles a call into the runtime, which is where effects and kernels live.
func (e *emitter) library(n *node, name string, args []*node, want *Type) (string, *Type) {
	if name == "fields" && e.natives.functions[name] {
		return e.termFields(n, args[0])
	}
	if e.natives.functions[name] {
		return e.native(n, "rt."+exported(name), args)
	}
	if name == "join" && len(args) == 2 {
		if code, t, ok := e.fuse(args[0], terminal{name: name, init: args[1], at: n}, want); ok {
			return code, t
		}
	}
	switch name {
	case "filled":
		value, t := e.expr(args[1], nil)
		if want != nil && want.K == tList && want.elem().known() {
			value, t = e.coerce(value, t, want.elem()), want.elem()
		} else if c := e.checked(n); c.K == tList && c.elem().known() {
			value, t = e.coerce(value, t, c.elem()), c.elem()
		}
		return "rt.Filled(" + e.args(args[:1], intType) + ", " + value + ")", of(tList, t)
	case "generate":
		at, ft := e.lambda(args[1], []*Type{intType}, nil)
		if c := e.checked(n); c.K == tList && c.elem().known() {
			at, ft = e.lambda(args[1], []*Type{intType}, c.elem())
		}
		return "rt.Generate(" + e.args(args[:1], intType) + ", " + at + ")", of(tList, ft.Ret)
	case "stream":
		items, t := e.expr(args[0], nil)
		return "rt.StreamOf(" + items + ")", of(tStream, t.elem())
	case "countFrom":
		return "rt.CountFrom(" + e.args(args, intType) + ")", of(tStream, intType)
	case "iterate":
		seed, t := e.expr(args[0], nil)
		if s := e.checked(n); s.K == tStream && s.elem().known() {
			seed, t = e.coerce(seed, t, s.elem()), s.elem()
		}
		next, _ := e.lambda(args[1], []*Type{t}, t)
		return "rt.Iterate(" + seed + ", " + next + ")", of(tStream, t)
	case "unfold":
		out := e.checked(n)
		seed, st := e.expr(args[0], nil)
		if out.K != tStream || !out.elem().known() {
			return e.fail(n, "cannot work out what this yields; annotate the result")
		}
		step := e.reg.record([]field{{"item", out.elem()}, {"next", st}}, nil)
		f, _ := e.lambda(args[1], []*Type{st}, of(tOption, step))
		split := fmt.Sprintf("func(p %s) (%s, %s) { return p.Item, p.Next }", step, out.elem(), st)
		return "rt.Unfold(" + seed + ", " + f + ", " + split + ")", out
	case "service":
		t := e.checked(n)
		if w := typeArgs(n); len(w) > 0 {
			t = of(tService, e.annotation(w[0]))
		}
		if t.K != tService || !t.elem().known() {
			return e.fail(n, "write what it is: service<Implementation, \"name\">(\"name\")")
		}
		return "rt.NewService[" + t.elem().String() + "](" + e.args(args, simple(tString)) + ")", t
	case "view":
		code, t := e.expr(args[0], nil)
		return "rt.View(" + code + ")", &Type{K: tUnion, Name: "rt.ListView", Args: []*Type{t.elem()}}
	case "schema":
		var t *Type
		if w := typeArgs(n); len(w) > 0 {
			t = e.annotation(w[0])
		} else if s := e.checked(n); s.K == tSchema {
			t = s.elem()
		}
		t = e.need(n, t)
		code, ok := e.derived(t)
		if !ok {
			if t.K == tAny {
				return e.fail(n, "a schema cannot tell the members of a union of values apart: use a union of records told apart by a `tag`")
			}
			return e.fail(n, "cannot write a schema for `%s`", strings.NewReplacer("rt.", "", "[", "<", "]", ">").Replace(t.String()))
		}
		return code, of(tSchema, t)
	case "__regex":
		return e.regex(n)
	case "lexer":
		return e.lexer(n)
	case "always", "choice", "optional", "many", "many1", "sepBy", "sepBy1", "enclosed", "chainLeft", "recursive":
		return e.combinator(n, name, args, want)
	case "skip":
		return e.fail(n, "`skip` marks a rule inside `lexer({ ... })`")
	case "between":
		t := e.checked(n).elem()
		lo, hi, ok := strings.Cut(t.Range, "..")
		if !ok {
			return e.fail(n, "cannot work out the range; write it: between<1, 10>(n)")
		}
		return "rt.Between(" + e.args(args, intType) + ", " + lo + ", " + hi + ")", of(tOption, t)
	case "Do": // over a dictionary; the other forms were named before the check
		if len(args) == 2 {
			return e.monadDo(n, args[0], args[1].child(kBlock).parent, want)
		}
		return e.fail(n, "`Do` is written `Do(function* () { ... })` or `Do(monad, function* (bind) { ... })`")
	case "__io", "__result", "__option", "__transaction":
		return e.do(n, strings.TrimPrefix(name, "__"), want)
	case "text":
		code, _ := e.expr(args[0], nil)
		return "rt.Text(" + code + ")", simple(tString)
	case "join":
		return "rt.Join(" + e.args(args, of(tList, simple(tString)), simple(tString)) + ")", simple(tString)
	case "range":
		return "rt.Range(" + e.args(args, intType) + ")", of(tList, intType)
	case "some":
		var w *Type
		if want != nil && want.K == tOption {
			w = want.elem()
		}
		code, t := e.value(args[0], w)
		return "rt.Some[" + t.String() + "](" + code + ")", of(tOption, t)
	case "none":
		t := e.need(n, e.wrapped(n, want, tOption))
		return "rt.None[" + t.String() + "]()", of(tOption, t)
	case "ok":
		var w *Type
		if want != nil && want.K == tResult {
			w = want.elem()
		}
		if !w.known() {
			if r := e.checked(n); r.K == tResult {
				w = r.elem()
			}
		}
		code, t := e.value(args[0], w)
		return "rt.Ok[" + t.String() + "](" + code + ")", of(tResult, t)
	case "err":
		t := e.need(n, e.wrapped(n, want, tResult))
		code, _ := e.expr(args[0], nil)
		return "rt.Err[" + t.String() + "](" + code + ")", of(tResult, t)
	case "list", "nonEmpty", "vec":
		t := e.wrapped(n, want, tList)
		var codes []string
		for _, a := range args {
			code, got := e.value(a, t)
			if !t.known() {
				t = got
			}
			codes = append(codes, code)
		}
		t = e.need(n, t)
		built := "rt.ListOf[" + t.String() + "](" + strings.Join(codes, ", ") + ")"
		if len(codes) > 0 && !slices.ContainsFunc(codes, func(code string) bool { return !literal.MatchString(code) }) {
			built = e.once(built) // nothing in it changes from one time to the next
		}
		return built, of(tList, t)
	case "withVec":
		items, t := e.expr(args[0], nil)
		var ret *Type
		if want.known() {
			ret = want
		}
		fn, ft := e.lambda(args[1], []*Type{t}, ret)
		return "(" + fn + ")(" + items + ")", ft.Ret
	case "print":
		var parts []string
		for _, a := range args {
			code, t := e.expr(a, nil)
			if saysItself(t) {
				code += ".Show()"
			}
			parts = append(parts, code)
		}
		return "rt.Print(" + strings.Join(parts, ", ") + ")", of(tIO, simple(tUnit))
	case "quantity":
		code, _ := e.expr(args[1], simple(tFloat))
		return code, simple(tFloat)
	case "newtype":
		if len(args) == 2 { // with a check: values are made by passing it
			base := e.checked(n).elem()
			if w := typeArgs(n); len(w) > 0 {
				base = e.annotation(w[0])
			}
			base = e.need(n, base)
			fn, _ := e.lambda(args[1], []*Type{base}, simple(tBool))
			return "rt.NewRefinement(" + fn + ")", of(tRefinement, base)
		}
		t := e.checked(n)
		if w := typeArgs(n); len(w) > 0 {
			t = of(tNewtype, e.annotation(w[0]))
		}
		if t.K != tNewtype {
			return e.fail(n, "write what it wraps: newtype<string, \"Name\">(\"Name\")")
		}
		return t.String() + "{}", t
	case "finite":
		return "rt.Finite(" + e.args(args, simple(tFloat)) + ")", of(tOption, simple(tFloat))
	case "dict":
		var k, v *Type
		if want != nil && want.K == tDict {
			k, v = want.Args[0], want.Args[1]
		} else if t := e.checked(n); t.K == tDict {
			k, v = t.Args[0], t.Args[1]
		}
		k, v = e.need(n, k), e.need(n, v)
		var order string
		if len(args) == 0 {
			order, _ = e.naturalOrder(n, k)
		} else {
			order = e.args(args, of(tOrd, k))
		}
		return fmt.Sprintf("rt.NewDict[%s, %s](%s)", k, v, order), of(tDict, k, v)
	case "show":
		code, t := e.expr(args[0], nil)
		if p := e.localParameter(args[0]); p != "" {
			return e.fail(args[0], "a function declared inside another cannot show its `%s`: declare it at the top level, where every caller is held to data", p)
		}
		e.needData(t, "shows")
		write, ok := e.shower(t)
		if !ok {
			return e.fail(args[0], "only data can be shown: this holds a function, a secret or a handle")
		}
		return write + "(" + code + ")", simple(tString)
	case "__same", "__flat":
		one, t := e.expr(args[0], nil)
		if name != "__flat" { // a bounded parameter is data already
			e.needData(t, "compares")
		}
		other, _ := e.expr(args[1], t)
		return e.same(one, other, t), simple(tBool)
	case "derive":
		var t *Type
		if w := typeArgs(n); len(w) > 0 {
			t = e.annotation(w[0])
		} else if want != nil && len(want.Args) == 1 {
			t = want.elem()
		}
		t = e.need(n, t)
		if compare, ok := e.comparer(t, map[string]bool{}); ok {
			return "rt.DeriveBy[" + t.String() + "](" + compare + ")", of(tDerived, t)
		}
		return "rt.Derive[" + t.String() + "]()", of(tDerived, t)
	case "pure":
		var w *Type
		if want != nil && want.K == tIO {
			w = want.elem()
		}
		if !w.known() {
			w = e.ioOf(n, want)
		}
		code, t := e.value(args[0], w)
		return "rt.Pure[" + t.String() + "](" + code + ")", of(tIO, t)
	case "fail":
		t := e.ioOf(n, want)
		if !t.known() {
			t = simple(tUnit)
		}
		code, _ := e.expr(args[0], nil)
		return "rt.Fail[" + t.String() + "](" + code + ")", of(tIO, t)
	case "forEach", "parallel":
		items, t := e.expr(args[0], nil)
		fn, ft := e.lambda(args[1], []*Type{t.elem()}, nil)
		goName := map[string]string{"forEach": "ForEach", "parallel": "Parallel"}[name]
		return "rt." + goName + "(" + items + ", " + fn + ")", of(tIO, of(tList, ft.Ret.elem()))
	case "readLine":
		return "rt.ReadLine()", of(tIO, of(tOption, named(tOpaque, "Untrusted")))
	case "now":
		return "rt.Now()", of(tIO, intType)
	case "sleep":
		return "rt.Sleep(" + e.args(args, intType) + ")", of(tIO, simple(tUnit))
	case "randomBelow":
		return "rt.RandomBelow(" + e.args(args, intType) + ")", of(tIO, intType)
	case "environment":
		return "rt.Environment(" + e.args(args, simple(tString)) + ")", of(tIO, of(tOption, named(tOpaque, "Untrusted")))
	case "reading", "writing", "appending":
		path, _ := e.expr(args[0], simple(tString))
		inner := e.ioOf(n, want)
		var ret *Type
		if inner.known() {
			ret = of(tIO, inner)
		}
		fn, ft := e.lambda(args[1], []*Type{named(tOpaque, "File")}, ret)
		return "rt." + exported(name) + "(" + path + ", " + fn + ")", ft.Ret
	case "get":
		return "rt.Get(" + e.args(args, simple(tString)) + ")", of(tIO, named(tOpaque, "Untrusted"))
	case "post":
		return "rt.Post(" + e.args(args, simple(tString)) + ")", of(tIO, named(tOpaque, "Untrusted"))
	case "serve", "withServer":
		handle := 0
		if name == "serve" {
			handle = 1
		}
		request, response := named(tRecord, "rt.Request"), named(tRecord, "rt.Response")
		h, _ := e.lambda(args[handle], []*Type{request}, of(tIO, response))
		if name == "serve" {
			on, _ := e.expr(args[0], intType)
			t := e.ioOf(n, want)
			if !t.known() {
				t = simple(tUnit)
			}
			return "rt.Serve[" + t.String() + "](" + on + ", " + h + ")", of(tIO, t)
		}
		inner := e.ioOf(n, want)
		var ret *Type
		if inner.known() {
			ret = of(tIO, inner)
		}
		use, ut := e.lambda(args[1], []*Type{simple(tString)}, ret)
		return "rt.WithServer(" + h + ", " + use + ")", ut.Ret
	case "scoped":
		inner := e.ioOf(n, want)
		var ret *Type
		if inner.known() {
			ret = of(tIO, inner)
		}
		fn, ft := e.lambda(args[0], []*Type{named(tOpaque, "Scope")}, ret)
		return "rt.Scoped(" + fn + ")", ft.Ret
	case "field":
		return e.fail(n, "`field(...)` is followed at once by `.set(value)` or `.update(change)`")
	case "validate":
		return e.validate(n, args)
	case "together":
		return e.together(n, args)
	case "counterexample":
		return e.counterexample(n, args)
	case "hole":
		return e.hole(n)
	case "both":
		a, at := e.expr(args[0], nil)
		b, bt := e.expr(args[1], nil)
		r := e.reg.record([]field{{"first", at.elem()}, {"second", bt.elem()}}, nil)
		pair := fmt.Sprintf("func(a %s, b %s) %s { return %s{First: a, Second: b} }", at.elem(), bt.elem(), r, r)
		return "rt.Both(" + a + ", " + b + ", " + pair + ")", of(tIO, r)
	case "channel":
		var t *Type
		if w := typeArgs(n); len(w) > 0 {
			t = e.annotation(w[0])
		} else if c := e.ioOf(n, want); c.K == tChannel {
			t = c.elem()
		}
		t = e.need(n, t)
		return "rt.NewChannel[" + t.String() + "](" + e.args(args, intType) + ")", of(tIO, of(tChannel, t))
	case "select":
		chans, t := e.expr(args[0], nil)
		fn, ft := e.lambda(args[1], []*Type{of(tOption, t.elem().elem()), intType}, nil)
		return "rt.Select(" + chans + ", " + fn + ")", ft.Ret
	case "timeout":
		millis, _ := e.expr(args[0], intType)
		work, t := e.expr(args[1], nil)
		return "rt.Timeout_(" + millis + ", " + work + ")", of(tIO, of(tOption, t.elem()))
	case "ref":
		var w *Type
		if x := typeArgs(n); len(x) > 0 {
			w = e.annotation(x[0])
		}
		code, t := e.value(args[0], w)
		return "rt.NewRef[" + t.String() + "](" + code + ")", of(tSTM, of(tRef, t))
	case "done":
		code, t := e.expr(args[0], nil)
		return "rt.Done(" + code + ")", of(tSTM, t)
	case "retry":
		t := e.need(n, e.wrapped(n, want, tSTM))
		return "rt.Retry[" + t.String() + "]()", of(tSTM, t)
	case "atomically":
		var w *Type
		if want != nil && want.K == tIO {
			w = of(tSTM, want.elem())
		}
		code, t := e.expr(args[0], w)
		return "rt.Atomically(" + code + ")", of(tIO, t.elem())
	case "database":
		t := named(tOpaque, "Database")
		if w := typeArgs(n); len(w) > 0 {
			t.Args = []*Type{e.annotation(w[0])}
		}
		return "rt.NewDatabase(" + e.args(args, simple(tString)) + ")", t
	case "ignore":
		code, _ := e.expr(args[0], nil)
		return e.block(simple(tUnit), func() { e.line("_ = %s\nreturn rt.Unit{}", code) }), simple(tUnit)
	case "absurd":
		t := e.choose(n, want)
		return e.block(t, func() { e.line("rt.Unreachable()\npanic(0)") }), t
	}
	return e.extra(n, name, args, want)
}

// property compiles `object.name`: a record field or a library constant.
func (e *emitter) property(n *node, want *Type) (string, *Type) {
	object, name := n.kids[0], n.kids[1].text
	if _, library := constants[object.text]; object.kind == kIdentifier && e.env[object.text] == nil && !library && !e.natives.constants[object.text] {
		return e.fail(n, "`%s.%s` cannot be used as a value here", object.text, name)
	}
	code, t := e.expr(object, nil)
	switch {
	case t.K == tService && name == "use":
		return code + ".Use()", of(tIO, t.elem())
	case (t.K == tOption || t.K == tResult) && name == "value":
		return code + ".Value", t.elem()
	case t.K == tResult && name == "error":
		et := e.checked(n)
		if et.known() && et.K != tAny {
			return code + ".Err.(" + et.String() + ")", et
		}
		return code + ".Err", simple(tAny)
	case t.K == tOrd || t.K == tDerived || t.K == tEq || t.K == tShow:
		el := t.elem()
		fieldType := map[string]*Type{"compare": {K: tFunc, Args: []*Type{el, el}, Ret: named(tUnion, "rt.Ordering")},
			"equals": {K: tFunc, Args: []*Type{el, el}, Ret: simple(tBool)}, "show": {K: tFunc, Args: []*Type{el}, Ret: simple(tString)}}[name]
		return code + "." + exported(name), fieldType
	case t.K == tRecord || t.K == tVariant:
		var fields []field
		var params []string
		if rec := e.recordByName(t.Name); rec != nil {
			fields, params = rec.fields, rec.params
		}
		for _, u := range e.reg.unions {
			for _, v := range u.variants {
				if v.goName != t.Name {
					continue
				}
				fields, params = v.fields, u.params
				// the field that told the case apart is not kept: it is what the case is
				if name == u.disc() && !u.builtin {
					switch u.told {
					case "bool":
						return v.tag, simple(tBool)
					case "int":
						return "rt.Int(" + v.tag + ")", intType
					}
					return strconv.Quote(v.tag), simple(tString)
				}
			}
		}
		for _, f := range fields {
			if f.ts == name {
				return code + "." + exported(name), substitute(f.typ, params, t.Args)
			}
		}
	case t.K == tUnit && name == "tag":
		return `"unit"`, simple(tString)
	case t.K == tUnion && !e.unionByName(t.Name).builtin && name == e.unionByName(t.Name).disc():
		switch e.unionByName(t.Name).told {
		case "bool":
			return "(" + code + ".Tag__() == \"true\")", simple(tBool)
		case "int":
			return "rt.TagNumber(" + code + ".Tag__())", intType
		}
		return code + ".Tag__()", simple(tString)
	case t.K == tUnion && name == "tag":
		return "rt.TagOf(" + code + ")", simple(tString)
	case t.K == tUnion:
		// Prefer exact single-variant narrowing before multi-variant `e.common` so
		// narrowed union accesses (e.g. `p.l` narrowed to `Expr__mul`) emit direct
		// `code.(Variant).Field` instead of a multi-case IIFE `switch`.
		if v, nt := e.narrowed(object, t); v != nil {
			if i := slices.IndexFunc(v.fields, func(f field) bool { return f.ts == name }); i >= 0 {
				u := e.unionByName(t.Name)
				if u != nil && u.nilLeaf {
					return code + "." + exported(name), substitute(v.fields[i].typ, u.params, t.Args)
				}
				return code + ".(" + nt.String() + ")." + exported(name), substitute(v.fields[i].typ, u.params, t.Args)
			}
		}
		if access, ft, ok := e.common(code, t, name); ok {
			return access, ft
		}
		return e.fail(n, "use match to look inside a union: not every case has `%s`", name)
	case t.K == tAny && name == "tag":
		return "rt.TagOf(" + code + ")", simple(tString)
	}
	if t.K == tNewtype && (name == "wrap" || name == "unwrap") {
		// these are functions the program may hand on; nothing exists at run time, so each is
		// the value given back
		if f := e.checked(n); f.K == tFunc && len(f.Args) == 1 && f.Ret.known() {
			return fmt.Sprintf("func(a__ %s) %s { return a__ }", f.Args[0], f.Ret), f
		}
	}
	// the checker has refused what a value does not have: what is left is a method not called
	said := e.typeString(e.typeOf(object).ID) // as the program writes it, not as Go names it
	return e.fail(n, "`.%s` of a `%s` cannot be passed on as it is; write a function that calls it, `(x) => value.%s(x)`", name, said, name)
}

// recordByName finds the record behind a generated Go name.
func (e *emitter) recordByName(goName string) *record {
	for _, r := range e.reg.records {
		if r.name == goName {
			return r
		}
	}
	return nil
}

// recordHas reports a record type with a field of this name.
func (e *emitter) recordHas(t *Type, name string) bool {
	if t == nil || t.K != tRecord {
		return false
	}
	rec := e.recordByName(t.Name)
	return rec != nil && slices.ContainsFunc(rec.fields, func(f field) bool { return f.ts == name })
}

// object builds a record or a member of a union.
func (e *emitter) object(n *node, want *Type) (string, *Type) {
	if slices.ContainsFunc(n.kids, func(p *node) bool { return p.kind == kSpread }) {
		return e.spread(n, want)
	}
	tag := ""
	values := map[string]*node{}
	var order []string
	for _, p := range n.kids {
		key, val := p.kids[0].text, p.kids[len(p.kids)-1]
		disc := "tag"
		if want != nil && want.K == tUnion {
			if u := e.unionByName(want.Name); u != nil {
				disc = u.disc()
			}
		}
		// a plain record may have a field named `tag`, and only a constant says which case
		_, kind, constant := constantText(val)
		if kind == "int" { // a number tells cases apart only where the union expected says so
			u := (*union)(nil)
			if want != nil && want.K == tUnion {
				u = e.unionByName(want.Name)
			}
			constant = u != nil && u.told == "int"
		}
		if key == disc && constant && !e.recordHas(want, key) {
			if text, _, ok := constantText(val); ok {
				tag = text
			} else {
				tag = val.text
			}
			continue
		}
		values[key] = val
		order = append(order, key)
	}
	if want != nil && (want.K == tOrd || want.K == tEq || want.K == tShow) {
		el := want.elem()
		takes := map[string]*Type{"equals": {K: tFunc, Args: []*Type{el, el}, Ret: simple(tBool)},
			"compare": {K: tFunc, Args: []*Type{el, el}, Ret: named(tUnion, "rt.Ordering")},
			"show":    {K: tFunc, Args: []*Type{el}, Ret: simple(tString)}}
		var out []string
		for _, key := range order {
			code, _ := e.expr(values[key], takes[key])
			out = append(out, exported(key)+": "+code)
		}
		return want.String() + "{" + strings.Join(out, ", ") + "}", want
	}
	if want != nil && !vague(want) && want.K != tUnion && want.K != tRecord {
		return e.fail(n, "a `%s` cannot be built by hand", want)
	}
	if want == nil || want.K != tUnion && want.K != tRecord {
		want = nil
		if s, ok := e.expected(n); ok {
			if c := e.resolve(s); c.K == tUnion || c.K == tRecord {
				want = c
			}
		}
	}
	build := func(goName string, fields []field, params []string, targs []*Type) (string, []*Type) {
		var out []string
		for _, key := range order {
			var ft *Type
			for _, f := range fields {
				if f.ts == key {
					ft = f.typ
				}
			}
			if ft != nil && hasParam(ft) && len(targs) == len(params) {
				ft = substitute(ft, params, targs)
			}
			if ft != nil && hasParam(ft) {
				ft = nil
			}
			code, got := e.value(values[key], ft)
			// a type parameter with no other source is read off the value
			for _, f := range fields {
				if f.ts == key && f.typ.K == tParam {
					if i := slices.Index(params, f.typ.Name); i >= 0 {
						if len(targs) != len(params) {
							targs = make([]*Type, len(params))
						}
						if !targs[i].known() {
							targs[i] = got
						}
					}
				}
			}
			out = append(out, exported(key)+": "+code)
		}
		name := goName
		if len(params) > 0 {
			name = (&Type{K: tVariant, Name: goName, Args: targs}).String()
		}
		return name + "{" + strings.Join(out, ", ") + "}", targs
	}
	if tag != "" {
		var u *union
		var v *variant
		for _, name := range e.reg.unionNames() {
			c := e.reg.unions[name]
			if want != nil && want.K == tUnion && c.name != want.Name {
				continue
			}
			for _, x := range c.variants {
				if x.tag == tag && len(x.fields) == len(order) && v == nil {
					u, v = c, x
				}
			}
		}
		if v == nil {
			return e.fail(n, "no union has a case `%s` with these fields", tag)
		}
		var targs []*Type
		if want != nil && want.K == tUnion {
			targs = want.Args
		}
		if u.nilLeaf {
			if v == u.emptyVar {
				return u.name + "(nil)", &Type{K: tUnion, Name: u.name}
			}
			code, _ := build(v.goName, v.fields, u.params, targs)
			return "&" + code, &Type{K: tUnion, Name: u.name}
		}
		code, targs := build(v.goName, v.fields, u.params, targs)
		return code, &Type{K: tUnion, Name: u.name, Args: targs}
	}
	if want != nil && want.K == tRecord {
		if rec := e.recordByName(want.Name); rec != nil {
			code, targs := build(rec.name, rec.fields, rec.params, want.Args)
			return code, &Type{K: tRecord, Name: rec.name, Args: targs}
		}
	}
	var fields []field
	var out []string
	for _, key := range order {
		code, t := e.expr(values[key], nil)
		fields = append(fields, field{key, t})
		out = append(out, exported(key)+": "+code)
	}
	r := e.reg.record(fields, nil)
	return r.String() + "{" + strings.Join(out, ", ") + "}", r
}

// common reads a field that every case of a union has, with one type.
func (e *emitter) common(code string, t *Type, name string) (string, *Type, bool) {
	u := e.unionByName(t.Name)
	if u == nil {
		return "", nil, false
	}
	var ft *Type
	// The checker allows the access only where every case the value can still be has the field,
	// so the cases without it cannot arrive: after `either(a, b)`, say.
	var having []*variant
	for _, v := range u.variants {
		i := slices.IndexFunc(v.fields, func(f field) bool { return f.ts == name })
		if i < 0 {
			continue
		}
		having = append(having, v)
		at := substitute(v.fields[i].typ, u.params, t.Args)
		if ft != nil && !same(ft, at) {
			return "", nil, false
		}
		ft = at
	}
	variantType := func(v *variant) string { return (&Type{K: tVariant, Name: v.goName, Args: t.Args}).String() }
	if len(having) == 0 {
		return "", nil, false
	}
	if u.nilLeaf {
		return code + "." + exported(name), ft, true
	}
	if len(having) == 1 {
		// Single-variant narrowed union field access: direct Go interface assertion avoids
		// emitting an IIFE + switch + any() re-boxing + rt.Unreachable() on every access.
		return code + ".(" + variantType(having[0]) + ")." + exported(name), ft, true
	}
	var b strings.Builder
	b.WriteString("switch v := any(" + code + ").(type) {\n")
	for _, v := range having {
		b.WriteString("case " + variantType(v) + ":\nreturn v." + exported(name) + "\n")
	}
	b.WriteString("}\nrt.Unreachable()\npanic(0)\n")
	body := b.String()
	return e.block(ft, func() { e.line("%s", body) }), ft, true
}

// closure is a top-level function as a value: it forwards to it with this context.
func (e *emitter) closure(name string, t *Type) string {
	var params, passed []string
	for i, a := range t.Args {
		params = append(params, fmt.Sprintf("a%d__ %s", i, a))
		passed = append(passed, fmt.Sprintf("a%d__", i))
	}
	return fmt.Sprintf("func(%s) %s { return %s(%s) }", strings.Join(params, ", "), t.Ret, ident(name),
		strings.Join(append([]string{"ctx__"}, passed...), ", "))
}

// tuple writes `[a, b]` as the record of its parts.
func (e *emitter) tuple(n *node, want *Type) (string, *Type) {
	t := e.choose(n, want)
	fields, params, ok := e.shape(t)
	var parts []*node
	for _, k := range n.kids {
		if !slices.Contains(typeNodes, k.kind) {
			parts = append(parts, k)
		}
	}
	if !ok || len(fields) != len(parts) {
		return e.fail(n, "the type of this tuple is not known here; annotate it, as in `const t: [Int, string] = ...`")
	}
	var out []string
	for i, part := range parts {
		of := substitute(fields[i].typ, params, t.Args)
		code, got := e.value(part, of)
		e.at = part
		out = append(out, exported(fields[i].ts)+": "+e.coerce(code, got, of))
	}
	return t.String() + "{" + strings.Join(out, ", ") + "}", t
}
