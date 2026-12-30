// Optimisations that change the shape of the output.
package main

import (
	"fmt"
)

// ---- IO fusion: a chain of andThen/map/bind becomes one function with plain statements ----

// isCall matches a method call by name.
func isCall(n *node, names ...string) (recv *node, name string, args []*node, ok bool) {
	for n.kind == kParen {
		n = n.kids[0]
	}
	if n.kind != kCall || n.kids[0].kind != kPropAccess {
		return nil, "", nil, false
	}
	callee := n.kids[0]
	for _, want := range names {
		if callee.kids[1].text == want {
			return callee.kids[0], want, callArgs(n), true
		}
	}
	return nil, "", nil, false
}

// fused writes the whole chain ending at n as one IO.
func (e *emitter) fused(n *node, want *Type) (string, *Type) {
	out := e.ioOf(n, want)
	outer := e.self
	e.self = nil
	var result *Type
	body := e.capture(func() {
		value, t := e.run(n, out)
		result = t
		if out.known() {
			value, result = e.coerce(value, t, out), out
		}
		e.line("return %s, nil", value)
	})
	e.self = outer
	// failure exits are written before the result type is known
	body = replaceSentinels(body, map[string]string{"§zero§": "*new(" + result.String() + ")"})
	return fmt.Sprintf("rt.IO[%s](func(ctx__ rt.Env) (%s, any) {\n%s})", result, result, body), of(tIO, result)
}

// run writes statements that execute an IO and returns the variable holding its value.
// want is the value type of the chain's last step, if it is known.
func (e *emitter) run(n *node, want ...*Type) (string, *Type) {
	var last *Type
	if len(want) > 0 && want[0].known() {
		last = want[0]
	}
	for n.kind == kParen {
		n = n.kids[0]
	}
	if recv, name, args, ok := isCall(n, "andThen", "map"); ok && !e.isNamedMonad(recv) {
		if t := e.peek(recv); t != nil && t.K == tIO {
			value, vt := e.run(recv)
			switch name {
			case "map":
				return e.apply(args[0], value, vt, nil, false)
			case "andThen":
				return e.apply(args[0], value, vt, last, true)
			}
		}
	}
	// OPT-C1: inline `recv.attempt()` directly so local `IO` closures stay on the stack.
	if e.opt.fuse {
		if recv, _, args, ok := isCall(n, "attempt"); ok && len(args) == 0 && !e.isNamedMonad(recv) {
			if t := e.peek(recv); t != nil && t.K == tIO {
				return e.runAttempt(recv)
			}
		}
	}
	if n.kind == kCall && n.kids[0].kind == kIdentifier && e.env[n.kids[0].text] == nil {
		args := callArgs(n)
		switch n.kids[0].text {
		case "pure":
			name := e.temp()
			code, t := e.value(args[0], last)
			e.line("%s := %s\n_ = %s", name, code, name)
			return name, t
		case "fail":
			if e.opt.fuse {
				outType := last
				if !outType.known() {
					outType = e.ioOf(n, nil)
				}
				if !outType.known() || outType.K == tNever {
					outType = simple(tUnit)
				}
				code, _ := e.expr(args[0], nil)
				e.line("return §zero§, %s", code)
				return "*new(" + outType.String() + ")", outType
			}
		case "__io":
			if e.opt.fuse {
				outType := last
				if !outType.known() {
					outType = e.ioOf(n, nil)
				}
				if outType.known() && !vague(outType) && outType.K != tNever {
					res := e.temp()
					e.line("var %s %s", res, outType)
					statements := doStatements(n)
					outer := e.self
					e.self = nil
					body := e.capture(func() {
						e.scope(func() {
							for _, s := range statements[:len(statements)-1] {
								e.doStatement("io", s)
							}
							v, vt := e.doReturn("io", statements[len(statements)-1], outType)
							e.line("%s = %s", res, e.coerce(v, vt, outType))
						})
					})
					e.self = outer
					e.line("{\n%s}\n_ = %s", body, res)
					return res, outType
				}
			}
		case "forEach":
			if e.opt.fuse {
				if res, rt, ok := e.runForEach(n, args, last); ok {
					return res, rt
				}
			}
		}
	}
	// OPT-C1: direct call to top-level `f__run` worker (0 closure alloc).
	if name, sig, ok := e.isDirectIOCall(n); ok {
		passed := e.directIOCallArgs(n, sig)
		v, failure := e.temp(), e.temp()
		e.line("%s, %s := %s__run(%s)\nif %s != nil {\nreturn §zero§, %s\n}\n_ = %s",
			v, failure, ident(name), passed, failure, failure, v)
		return v, sig.Ret.elem()
	}
	// `fail` yields nothing, so it takes the type of the place it stands in
	var expected *Type
	if last != nil && n.kind == kCall && n.kids[0].kind == kIdentifier && n.kids[0].text == "fail" && e.env["fail"] == nil {
		expected = of(tIO, last)
	}
	code, t := e.expr(n, expected)
	name, failure := e.temp(), e.temp()
	e.line("%s, %s := %s(ctx__)\nif %s != nil {\nreturn §zero§, %s\n}\n_ = %s", name, failure, code, failure, failure, name)
	return name, t.elem()
}

// peek gives a receiver's type without writing anything.
func (e *emitter) peek(n *node) *Type {
	t := e.checked(n)
	if t.K == tIO {
		return t
	}
	return nil
}

// isNamedMonad spots `optionMonad`/`listMonad`, whose calls can be compiled directly.
func (e *emitter) isNamedMonad(n *node) bool {
	return n.kind == kIdentifier && e.env[n.text] == nil && (n.text == "optionMonad" || n.text == "listMonad")
}

// apply inlines `(x) => body` with x bound to value. If io, the body is itself run.
func (e *emitter) apply(fn *node, value string, t *Type, ret *Type, io bool) (string, *Type) {
	if fn.kind != kArrowFn {
		code, ft := e.expr(fn, nil)
		if !io {
			name := e.temp()
			e.line("%s := %s(%s)", name, code, value)
			return name, ft.Ret
		}
		name, failure := e.temp(), e.temp()
		e.line("%s, %s := %s(%s)(ctx__)\nif %s != nil {\nreturn §zero§, %s\n}\n_ = %s", name, failure, code, value, failure, failure, name)
		return name, ft.Ret.elem()
	}
	p := parts(fn)
	result := e.temp()
	var rt *Type
	var body string
	e.scope(func() {
		bind := ""
		if len(p.params) > 0 {
			bind = e.bindParam(p.params[0], value, t)
		}
		// Straight-line bodies are written in place; branches need a variable declared first.
		inner := p.body
		for inner.kind == kParen {
			inner = inner.kids[0]
		}
		body = e.capture(func() {
			e.out.WriteString(bind)
			switch {
			case io && e.straight(inner):
				v, vt := e.run(inner, ret)
				rt = vt
				e.line("%s = %s", result, v)
			case io:
				rt = ret
				if !rt.known() {
					rt = e.bodyType(p.body).elem()
				}
				if !rt.known() {
					rt = simple(tUnit)
				}
				e.runBranches(p.body, rt, result)
			default:
				rt = ret
				if !rt.known() {
					rt = e.bodyType(p.body)
				}
				e.into(p.body, rt, dest{assign: result})
			}
		})
	})
	e.line("var %s %s\n{\n%s}\n_ = %s", result, rt, body, result)
	return result, rt
}

// straight reports a body with no branches: a call chain.
func (e *emitter) straight(n *node) bool {
	if n.kind == kCall && n.kids[0].kind == kIdentifier && n.kids[0].text == "match" {
		return false
	}
	return n.kind == kCall || n.kind == kIdentifier
}

// runBranches runs an IO chosen by a condition, a match or a block, assigning to result.
func (e *emitter) runBranches(n *node, t *Type, result string) {
	for n.kind == kParen {
		n = n.kids[0]
	}
	switch {
	case n.kind == kBlock:
		e.scope(func() {
			for _, s := range n.kids {
				switch s.kind {
				case kVarStmt:
					e.local(s)
				case kReturn:
					e.runBranches(s.kids[0], t, result)
				}
			}
		})
	case n.kind == kConditional:
		cond, _ := e.expr(n.kids[0], simple(tBool))
		e.line("if %s {", cond)
		e.scope(func() { e.runBranches(n.kids[2], t, result) })
		e.line("} else {")
		e.scope(func() { e.runBranches(n.kids[4], t, result) })
		e.line("}")
	case n.kind == kCall && n.kids[0].kind == kIdentifier && n.kids[0].text == "match":
		if e.opt.fuse {
			// OPT-C1: run each match arm directly into `result` with zero intermediate `rt.IO` closure.
			e.match(n, of(tIO, t), dest{assign: result, io: t})
		} else {
			// each arm yields an IO; choose it, then run it
			name := e.temp()
			e.line("var %s rt.IO[%s]", name, t)
			e.match(n, of(tIO, t), dest{assign: name})
			failure := e.temp()
			value := e.temp()
			e.line("%s, %s := %s(ctx__)\nif %s != nil {\nreturn §zero§, %s\n}\n%s = %s", value, failure, name, failure, failure, result, value)
		}
	case e.straight(n):
		v, vt := e.run(n, t)
		e.line("%s = %s", result, e.coerce(v, vt, t))
	default:
		code, got := e.expr(n, of(tIO, t))
		value, failure := e.temp(), e.temp()
		e.line("%s, %s := (%s)(ctx__)\nif %s != nil {\nreturn §zero§, %s\n}\n%s = %s", value, failure, e.coerce(code, got, of(tIO, t)), failure, failure, result, value)
	}
}

// ---- loop inlining: map, filter and fold over a literal function become loops ----

// loop compiles a list operation to an inline `for`, saving a closure and a call per element.
func (e *emitter) loop(n, object *node, name string, args []*node, want *Type) (string, *Type, bool) {
	if !e.hoist {
		return "", nil, false
	}
	switch { // `fuse` says whether a loop is wanted with optimization off: it is for the lazy
	case name == "fold" && len(args) == 2 && (literalFn(args[1]) || e.namedFn(args[1], 2)):
		if code, t, ok := e.fuse(object, terminal{name: name, fn: args[1], init: args[0], at: n}, want); ok {
			return code, t, true
		}
	case (name == "map" || name == "filter" || name == "count") && len(args) == 1 && e.stageFn(args[0]):
		if code, t, ok := e.fuse(object, terminal{name: name, fn: args[0], at: n}, want); ok {
			return code, t, true
		}
	case (name == "find" || name == "any" || name == "all" || name == "partition" || name == "takeWhile" || name == "flatMap") && len(args) == 1 && e.stageFn(args[0]):
		if code, t, ok := e.fuse(object, terminal{name: name, fn: args[0], at: n}, want); ok {
			return code, t, true
		}
	case (name == "take" || name == "drop") && len(args) == 1 && !hasStep(args[0]):
		if code, t, ok := e.fuse(object, terminal{name: name, fn: args[0], at: n}, want); ok {
			return code, t, true
		}
	case (name == "len" || name == "sum" || name == "maximum" || name == "minimum") && len(args) == 0:
		if code, t, ok := e.fuse(object, terminal{name: name, at: n}, want); ok {
			return code, t, true
		}
	}
	if !e.opt.loops {
		return "", nil, false
	}
	fnAt := map[string]int{"map": 0, "filter": 0, "fold": 1}
	at, known := fnAt[name]
	if !known || at >= len(args) || args[at].kind != kArrowFn || parts(args[at]).body.kind == kBlock {
		return "", nil, false
	}
	if t := e.checked(object); t.K != tList {
		return "", nil, false
	}
	recv, t := e.expr(object, nil)
	if t.K != tList {
		return "", nil, false
	}
	p := parts(args[at])
	source, result, item := e.temp(), e.temp(), e.temp()
	e.line("%s := %s", source, recv)
	bind := func(i int, value string, vt *Type) string {
		if i >= len(p.params) {
			return ""
		}
		return e.bindParam(p.params[i], value, vt)
	}
	var rt *Type
	switch name {
	case "fold":
		var acc *Type
		if want.known() {
			acc = want
		} else if c := e.checked(n); c.known() {
			acc = c
		}
		start, st := e.value(args[0], acc)
		rt = st
		e.line("var %s %s = %s", result, st, start)
		e.scope(func() {
			head := bind(0, result, st) + bind(1, item, t.elem())
			body := e.capture(func() { e.into(p.body, st, dest{assign: result}) })
			e.line("for _, %s := range %s.Items {\n%s%s}", item, source, head, body)
		})
		return result, rt, true
	case "map":
		e.scope(func() {
			head := bind(0, item, t.elem())
			var want1 *Type
			if want != nil && want.K == tList && want.elem().known() {
				want1 = want.elem()
			}
			if !want1.known() {
				want1 = e.bodyType(p.body)
			}
			var code string
			var got *Type
			pre := e.capture(func() { code, got = e.value(p.body, want1) })
			rt = of(tList, got)
			e.line("%s := make([]%s, len(%s.Items))", result, got, source)
			index := e.temp()
			e.line("for %s, %s := range %s.Items {\n%s%s%s[%s] = %s\n}", index, item, source, head, pre, result, index, code)
		})
		return "rt.ListOf(" + result + "...)", rt, true
	}
	e.scope(func() {
		head := bind(0, item, t.elem())
		var cond string
		pre := e.capture(func() { cond, _ = e.expr(p.body, simple(tBool)) })
		e.line("var %s []%s", result, t.elem())
		e.line("for _, %s := range %s.Items {\n%s%sif %s {\n%s = append(%s, %s)\n}\n}", item, source, head, pre, cond, result, result, item)
	})
	return "rt.ListOf(" + result + "...)", t, true
}
