// The forms of the design that Go has no counterpart for: a field replaced by its path, every
// failure gathered, records of tasks, properties tried on generated values, and holes.
package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// pathed reads `(x) => x.a.b[0]` as the names it walks through; a tuple's part is its number.
func pathed(fn *node) ([]string, bool) {
	if fn.kind != kArrowFn {
		return nil, false
	}
	a := parts(fn)
	if len(a.params) != 1 || a.params[0].kids[0].kind != kIdentifier {
		return nil, false
	}
	from := a.params[0].kids[0].text
	var path []string
	for n := unparen(a.body); ; n = unparen(n.kids[0]) {
		switch {
		case n.kind == kPropAccess && n.kids[len(n.kids)-1].kind == kIdentifier && len(n.kids) == 2:
			path = append(path, n.kids[1].text)
		case n.kind == kElement && (n.kids[len(n.kids)-1].kind == kNumber || n.kids[len(n.kids)-1].kind == kWhole):
			path = append(path, n.kids[len(n.kids)-1].text)
		default:
			slices.Reverse(path)
			return path, n.kind == kIdentifier && n.text == from && len(path) > 0
		}
	}
}

// fieldCall reads `field(whole, path).set(value)` and `.update(change)`.
func (e *emitter) fieldCall(n *node) (whole, path *node, verb string, ok bool) {
	callee := n.kids[0]
	of_, verb := callee.kids[0], callee.kids[len(callee.kids)-1].text
	if of_.kind != kCall || of_.kids[0].kind != kIdentifier || of_.kids[0].text != "field" || verb != "set" && verb != "update" {
		return nil, nil, "", false
	}
	if _, own := e.env["field"]; own {
		return nil, nil, "", false
	}
	if from := callArgs(of_); len(from) == 2 && len(callArgs(n)) == 1 {
		return from[0], from[1], verb, true
	}
	return nil, nil, "", false
}

// unjudged leaves the numbers of a part already refused alone: one reason is said, not two.
func (e *emitter) unjudged(n *node) {
	e.judged[n] = true
	for _, k := range n.kids {
		e.unjudged(k)
	}
}

// replace compiles one of those: a copy of the structs on the way, with the one field written.
// What is held by pointer is copied first.
func (e *emitter) replace(n *node, name string, args []*node, want *Type) (string, *Type) {
	whole, t := e.expr(args[0], want)
	path, ok := pathed(args[1])
	if !ok {
		// said once; the whole is still what it was, so nothing else is said on its account
		e.fail(args[1], "the second argument of `field` names a field: `(x) => x.a.b`")
		e.unjudged(args[2])
		return whole, t
	}
	var body strings.Builder
	at, ft := "w", t
	for i, step := range path {
		fields, params, ok := e.shape(ft)
		found := slices.IndexFunc(fields, func(f field) bool { return f.ts == step })
		if !ok || found < 0 {
			e.fail(args[1], "`field` changes a field of a record; `%s` is not one here (take a union apart with `match` first)", step)
			e.unjudged(args[2])
			return whole, t
		}
		if ft.K == tRecord {
			if rec := e.recordByName(ft.Name); rec != nil && e.reg.boxed[rec.name] {
				fmt.Fprintf(&body, "c%d := *%s\n%s = &c%d\n", i, at, at, i)
			}
		}
		at, ft = at+"."+exported(step), substitute(fields[found].typ, params, ft.Args)
	}
	var given, kind string
	if name == "set" {
		value, vt := e.expr(args[2], ft)
		given, kind = e.coerce(value, vt, ft), ft.String()
		fmt.Fprintf(&body, "%s = v\n", at)
	} else {
		fn, _ := e.lambda(args[2], []*Type{ft}, ft)
		given, kind = fn, fmt.Sprintf("func(%s) %s", ft, ft)
		fmt.Fprintf(&body, "%s = v(%s)\n", at, at)
	}
	return fmt.Sprintf("func(w %s, v %s) %s {\n%sreturn w\n}(%s, %s)", t, kind, t, body.String(), whole, given), t
}

// named_ is one `name: value` of a record written as an argument.
type named_ struct {
	name  string
	value *node
}

// written_ reads the record that `validate` and `together` take: written out, so each part is known.
func (e *emitter) written_(n *node, form string) ([]named_, bool) {
	if n.kind != kObjectLit {
		e.fail(n, "`%s` takes a record written out here: `%s({ a: ..., b: ... })`", form, form)
		return nil, false
	}
	var out []named_
	for _, p := range n.kids {
		switch p.kind {
		case kPropAssign:
			out = append(out, named_{p.kids[0].text, p.kids[len(p.kids)-1]})
		case kShorthand:
			out = append(out, named_{p.kids[0].text, p.kids[0]})
		default:
			e.fail(p, "`%s` takes each part by name", form)
			return nil, false
		}
	}
	return out, len(out) > 0
}

// validate compiles `validate({ a, b })`: a record of every value, or a list of every error.
func (e *emitter) validate(n *node, args []*node) (string, *Type) {
	entries, ok := e.written_(args[0], "validate")
	if !ok {
		return e.fail(n, "`validate` needs at least one part")
	}
	failure := simple(tAny)
	if whole := e.checked(n); whole.Fails != nil && whole.Fails.K == tList && whole.Fails.elem().known() {
		failure = whole.Fails.elem()
	}
	var fields []field
	var params, given, checks, built []string
	for i, p := range entries {
		code, t := e.expr(p.value, nil)
		if t.K != tResult {
			return e.fail(p.value, "`validate` takes results; `%s` is a `%s`", p.name, t)
		}
		fields = append(fields, field{p.name, t.elem()})
		params = append(params, fmt.Sprintf("p%d %s", i, t))
		given = append(given, code)
		caught := fmt.Sprintf("p%d.Err", i)
		if failure.K != tAny {
			caught = e.coerce(caught, simple(tAny), failure)
		}
		checks = append(checks, fmt.Sprintf("if p%d.IsErr {\nfailed = append(failed, %s)\n}\n", i, caught))
		built = append(built, fmt.Sprintf("%s: p%d.Value", exported(p.name), i))
	}
	r := e.reg.record(fields, nil)
	return fmt.Sprintf("func(%s) rt.Result[%s] {\nvar failed []%s\n%sif failed != nil {\nreturn rt.Err[%s](rt.List[%s]{Items: failed})\n}\nreturn rt.Ok(%s{%s})\n}(%s)",
		strings.Join(params, ", "), r, failure, strings.Join(checks, ""), r, failure, r, strings.Join(built, ", "), strings.Join(given, ", ")), of(tResult, r)
}

// together compiles `together({ a, b })`: each effect in a goroutine of its own, each writing
// its field of one record.
func (e *emitter) together(n *node, args []*node) (string, *Type) {
	entries, ok := e.written_(args[0], "together")
	if !ok {
		return e.fail(n, "`together` needs at least one part")
	}
	var fields []field
	var params, given, names []string
	for i, p := range entries {
		code, t := e.expr(p.value, nil)
		if t.K != tIO {
			return e.fail(p.value, "`together` takes effects; `%s` is a `%s`", p.name, t)
		}
		fields = append(fields, field{p.name, t.elem()})
		params = append(params, fmt.Sprintf("p%d %s", i, t))
		given, names = append(given, code), append(names, p.name)
	}
	r := e.reg.record(fields, nil)
	steps := make([]string, len(names))
	for i, name := range names {
		steps[i] = fmt.Sprintf("func(env rt.Env, r *%s) (failed any) {\nr.%s, failed = p%d(env)\nreturn\n},\n", r, exported(name), i)
	}
	return fmt.Sprintf("func(%s) rt.IO[%s] {\nreturn rt.Together[%s](\n%s)\n}(%s)",
		strings.Join(params, ", "), r, r, strings.Join(steps, ""), strings.Join(given, ", ")), of(tIO, r)
}

// counterexample compiles a property: values are made from the type's schema, checks and all.
func (e *emitter) counterexample(n *node, args []*node) (string, *Type) {
	var t *Type
	switch {
	case len(typeArgs(n)) > 0:
		t = e.annotation(typeArgs(n)[0])
	case args[0].kind == kArrowFn: // written here: the parameter's annotation says it
		if a := parts(args[0]); len(a.params) == 1 && len(a.params[0].kids) > 1 {
			t = e.annotation(a.params[0].kids[len(a.params[0].kids)-1])
		}
	case args[0].kind == kIdentifier: // named: its signature says it
		if f := e.env[args[0].text]; f != nil && f.K == tFunc && len(f.Args) == 1 {
			t = f.Args[0]
		}
	}
	if c := e.checked(n); t == nil && c.K == tOption {
		t = c.elem()
	}
	t = e.need(n, t)
	schema, ok := e.derived(t)
	if !ok {
		return e.fail(n, "values of `%s` cannot be made up: a property takes data only", t)
	}
	fn, _ := e.lambda(args[0], []*Type{t}, simple(tBool))
	return "rt.Counterexample(" + schema + ", " + fn + ")", of(tOption, t)
}

// hole stops the compiling, saying what is wanted and which names could be used to write it.
func (e *emitter) hole(n *node) (string, *Type) {
	var reach []string
	for name, t := range e.env {
		if !e.isTop(name) && t != nil && t.known() {
			reach = append(reach, strconv.Quote(name+": "+strings.NewReplacer("rt.", "", "[", "<", "]", ">").Replace(t.String())))
		}
	}
	slices.Sort(reach)
	in := ""
	if len(reach) > 0 {
		in = "; in reach: " + strings.ReplaceAll(strings.Join(reach, ", "), `"`, "`")
	}
	return e.fail(n, "a hole: write a `%s` here%s", e.typeString(e.typeOf(n).ID), in)
}
