// Direct-Style IO Worker-Wrapper Emission (`OPT-C1`).
//
// In TypeStrict, `IO[T]` is represented as `func(rt.Env) (T, any)`. Naively emitting every
// `IO`-returning top-level function as returning a freshly allocated closure causes millions
// of short-lived heap allocations in async/transactional workloads (`doxbee`, `async_fs`,
// `sync_fs`, `docs_file`) even when the caller immediately invokes `f(args)(ctx__)`.
//
// Powered by the whole-program `astIndex`, Stage 1 emits a direct-style worker
// `func f__run(ctx__ rt.Env, args...) (T, any)` for every non-generic top-level `IO`
// function alongside a 3-line wrapper `func f(ctx__ rt.Env, args...) rt.IO[T]` for
// first-class / deferred uses (`timeout`, `both`, `fork`, closures).
// Inside `e.run`, `e.intoDirectIO`, `e.step`, and `e.runBranches`:
//   - Direct calls to `f(args)` invoke `f__run(ctx__, args...)` with 0 closure allocations.
//   - `pure(v)` / `fail(e)` compile directly to `return v, nil` / `return zero, e`.
//   - `Do(function* () { ... })` and `match` arms execute inline without closure wrappers.
//   - `io.attempt()` calls the underlying worker/closure directly so local `IO` closures
//     never escape to the heap.
//   - `forEach(items, (x) => body)` (and `forEach(range(a, b), ...)`) lowers into a direct
//     Go `for` loop with zero closure or range-slice allocations.
package main

import (
	"fmt"
	"strings"
)

// directIOCallArgs formats `(ctx__, arg0, arg1, ...)` for a direct call to a top-level
// `f__run` worker using the exact same coercion rules as normal calls in `expr.go`.
func (e *emitter) directIOCallArgs(n *node, sig *Type) string {
	passed := e.args(callArgs(n), sig.Args...)
	return strings.TrimSuffix("ctx__, "+passed, ", ")
}

// isDirectIOCall reports whether n is a direct call to an eligible top-level `f__run` worker.
func (e *emitter) isDirectIOCall(n *node) (string, *Type, bool) {
	if !e.opt.fuse || n.kind != kCall || n.kids[0].kind != kIdentifier {
		return "", nil, false
	}
	name := n.kids[0].text
	if !e.directIO[name] || !e.isTop(name) {
		return "", nil, false
	}
	sig := e.env[name]
	if sig == nil || sig.K != tFunc || len(e.typeParams[sig]) > 0 {
		return "", nil, false
	}
	return name, sig, true
}

// emitDirectIO emits both the direct-style worker `func f__run(ctx__, ...) (R, any)` and
// the thin `func f(ctx__, ...) rt.IO[R]` wrapper for a top-level IO-returning function.
func (e *emitter) emitDirectIO(name string, fn *node, a arrow, sig *Type) {
	resType := sig.Ret.elem()
	var params []string
	self := &selfCall{name: name}
	e.scope(func() {
		var unpack strings.Builder
		for i, p := range a.params {
			pname, statements := e.parameter(p, sig.Args[i])
			unpack.WriteString(statements)
			self.params = append(self.params, pname)
			params = append(params, pname+" "+sig.Args[i].String())
		}
		outer, statements := e.self, e.opt.stmt
		if tailCalls(a.body, name) {
			e.self, e.opt.stmt = self, true
		}
		looping := bindsThrough(a.body, []string{name}, false)
		var body string
		if looping {
			for i, p := range self.params {
				self.state = append(self.state, tcoParam(p, i)+"l")
			}
			e.self, e.opt.stmt = self, true
			turns := e.capture(func() { e.step(a.body, dest{io: resType}) })
			e.self, e.opt.stmt = outer, statements

			var from []string
			var copies strings.Builder
			for i, p := range self.params {
				tp := tcoParam(p, i)
				params[i] = tp + " " + sig.Args[i].String()
				from = append(from, tp)
				if p == "_" {
					fmt.Fprintf(&copies, "_ = %s\n", self.state[i])
				} else {
					fmt.Fprintf(&copies, "%s := %s\n_ = %s\n", p, self.state[i], p)
				}
			}
			var b strings.Builder
			if len(self.state) > 0 {
				fmt.Fprintf(&b, "%s := %s\n", strings.Join(self.state, ", "), strings.Join(from, ", "))
			}
			fmt.Fprintf(&b, "for {\nrt.Check(ctx__)\n%s}\n",
				replaceSentinels(copies.String()+unpack.String()+turns, map[string]string{"§zero§": "*new(" + resType.String() + ")"}))
			body = b.String()
		} else {
			captured := e.capture(func() { e.intoDirectIO(a.body, resType) })
			e.self, e.opt.stmt = outer, statements
			captured = replaceSentinels(unpack.String()+captured, map[string]string{"§zero§": "*new(" + resType.String() + ")"})
			if self.used {
				for i := range params {
					params[i] = tcoParam(self.params[i], i) + " " + sig.Args[i].String()
				}
				var copies strings.Builder
				for i, p := range self.params {
					if p == "_" {
						fmt.Fprintf(&copies, "_ = %s\n", tcoParam(p, i))
					} else {
						fmt.Fprintf(&copies, "%s := %s\n_ = %s\n", p, tcoParam(p, i), p)
					}
				}
				body = "for {\nrt.Check(ctx__)\n" + copies.String() + captured + "}\n"
			} else {
				body = captured
			}
		}

		goName := ident(name)
		fmt.Fprintf(&e.decls, "// [stage1:direct-io] direct-style IO worker (0 closure alloc)\nfunc %s__run(%s) (%s, any) {\n%s}\n\n",
			goName, withContext(params), resType, body)

		// Thin wrapper preserving first-class `rt.IO[R]` semantics for deferred/combinator callers.
		var wParams, wArgs []string
		for i, t := range sig.Args {
			p := fmt.Sprintf("a%d__", i)
			wParams = append(wParams, p+" "+t.String())
			wArgs = append(wArgs, p)
		}
		callArgs := strings.TrimSuffix("ctx__, "+strings.Join(wArgs, ", "), ", ")
		fmt.Fprintf(&e.decls, "func %s(%s) %s {\nreturn rt.IO[%s](func(ctx__ rt.Env) (%s, any) {\nreturn %s__run(%s)\n})\n}\n\n",
			goName, withContext(wParams), sig.Ret, resType, resType, goName, callArgs)
	})
}

// intoDirectIO compiles an IO-typed expression directly as statements returning `(resType, any)`
// inside a `f__run` worker (or non-tail leaf of an IO loop), avoiding `rt.IO` closure allocations.
func (e *emitter) intoDirectIO(n *node, resType *Type) {
	for n.kind == kParen {
		n = n.kids[0]
	}
	switch n.kind {
	case kBlock:
		if keep, then, other, choice := sunk(n.kids); choice != nil {
			e.scope(func() { e.branches(keep, then, other, choice, of(tIO, resType), dest{io: resType}) })
			return
		}
		e.scope(func() {
			for _, s := range n.kids {
				switch s.kind {
				case kVarStmt:
					e.local(s)
				case kReturn:
					e.intoDirectIO(s.kids[0], resType)
				case kExprStmt:
					call := s.kids[0]
					if call.kind == kCall && call.kids[0].text == "ignore" {
						code, _ := e.expr(call.kids[len(call.kids)-1], nil)
						e.line("_ = %s", code)
						continue
					}
					e.fail(s, "a block holds `const` and `return`")
				case kTypeAlias:
					e.fail(s, "a type is declared at the top level, not inside a block")
				default:
					e.fail(s, "a block holds `const` and `return`")
				}
			}
		})
		return
	case kConditional:
		cond, _ := e.expr(n.kids[0], simple(tBool))
		e.line("if %s {", cond)
		e.scope(func() { e.intoDirectIO(n.kids[2], resType) })
		e.line("} else {")
		e.scope(func() { e.intoDirectIO(n.kids[4], resType) })
		e.line("}")
		return
	case kCall:
		if value, arms, ok := chain(n); ok {
			e.chooseArms(value, arms, func(p arrow) { e.intoDirectIO(p.body, resType) })
			return
		}
		callee := n.kids[0]
		if callee.kind == kIdentifier && callee.text == "match" && e.env["match"] == nil {
			e.match(n, of(tIO, resType), dest{io: resType})
			return
		}
		// Self tail call inside a direct-style IO worker (non-bindsThrough recursion).
		if e.self != nil && callee.kind == kIdentifier && e.self.has(callee.text) && e.isTop(callee.text) {
			e.tailCall(n)
			return
		}
		// `pure(v)` -> `return v, nil` (0 closure alloc)
		if callee.kind == kIdentifier && callee.text == "pure" && e.env["pure"] == nil {
			args := callArgs(n)
			code, _ := e.value(args[0], resType)
			e.line("return %s, nil", code)
			return
		}
		// `fail(err)` -> `return *new(R), err` (0 closure alloc)
		if callee.kind == kIdentifier && callee.text == "fail" && e.env["fail"] == nil {
			args := callArgs(n)
			code, _ := e.expr(args[0], nil)
			e.line("return *new(%s), %s", resType, code)
			return
		}
		// `Do(function* () { ... })` -> inline statements directly into worker (0 closure alloc)
		if callee.kind == kIdentifier && callee.text == "__io" {
			statements := doStatements(n)
			outer := e.self
			e.self = nil
			e.scope(func() {
				for _, s := range statements[:len(statements)-1] {
					e.doStatement("io", s)
				}
				value, t := e.doReturn("io", statements[len(statements)-1], resType)
				e.line("return %s, nil", e.coerce(value, t, resType))
			})
			e.self = outer
			return
		}
		// Direct tail call to another top-level `f__run` worker (0 closure alloc)
		if name, sig, ok := e.isDirectIOCall(n); ok {
			passed := e.directIOCallArgs(n, sig)
			elem := sig.Ret.elem()
			if same(elem, resType) {
				e.line("return %s__run(%s)", ident(name), passed)
			} else {
				v, err := e.temp(), e.temp()
				e.line("%s, %s := %s__run(%s)\nif %s != nil {\nreturn *new(%s), %s\n}\nreturn %s, nil",
					v, err, ident(name), passed, err, resType, err, e.coerce(v, elem, resType))
			}
			return
		}
		// Fused `andThen` / `map` / `attempt` / `forEach` chains execute inline with 0 outer closure.
		if recv, _, _, ok := isCall(n, "andThen", "map", "attempt"); ok && !e.isNamedMonad(recv) {
			if t := e.peek(recv); t != nil && t.K == tIO {
				outer := e.self
				e.self = nil
				v, vt := e.run(n, resType)
				e.self = outer
				e.line("return %s, nil", e.coerce(v, vt, resType))
				return
			}
		}
		if callee.kind == kIdentifier && callee.text == "forEach" && e.env["forEach"] == nil {
			outer := e.self
			e.self = nil
			v, vt := e.run(n, resType)
			e.self = outer
			e.line("return %s, nil", e.coerce(v, vt, resType))
			return
		}
	}
	code, got := e.expr(n, of(tIO, resType))
	e.line("return (%s)(ctx__)", e.coerce(code, got, of(tIO, resType)))
}

// runAttempt executes `recv.attempt()` directly in-line without allocating an `rt.Attempt`
// closure, allowing local `IO` closures (like `const work = Do(...)`) to stay stack-allocated.
func (e *emitter) runAttempt(recv *node) (string, *Type) {
	var v, failure string
	var elem *Type
	if name, sig, ok := e.isDirectIOCall(recv); ok {
		passed := e.directIOCallArgs(recv, sig)
		v, failure = e.temp(), e.temp()
		elem = sig.Ret.elem()
		e.line("%s, %s := %s__run(%s)", v, failure, ident(name), passed)
	} else {
		code, t := e.expr(recv, nil)
		v, failure = e.temp(), e.temp()
		elem = t.elem()
		e.line("%s, %s := (%s)(ctx__)", v, failure, code)
	}
	res := e.temp()
	e.line("var %s rt.Result[%s]\nif %s != nil {\n%s = rt.Err[%s](%s)\n} else {\n%s = rt.Ok[%s](%s)\n}\n_ = %s",
		res, elem, failure, res, elem, failure, res, elem, v, res)
	return res, of(tResult, elem)
}

// runForEach executes `forEach(items, (x) => body)` as a direct Go `for` loop inside an
// active IO execution context, eliminating the `rt.ForEach` closure AND (when `items` is
// `range(from, to)`) eliminating the intermediate `rt.Range` slice allocation entirely.
func (e *emitter) runForEach(n *node, args []*node, last *Type) (string, *Type, bool) {
	if len(args) != 2 || args[1].kind != kArrowFn {
		return "", nil, false
	}
	var elemRet *Type
	if last != nil && last.K == tList && last.elem().known() {
		elemRet = last.elem()
	} else if c := e.checked(n); c.K == tIO && c.elem().K == tList && c.elem().elem().known() {
		elemRet = c.elem().elem()
	}
	if !elemRet.known() || vague(elemRet) || elemRet.K == tNever {
		return "", nil, false
	}
	p := parts(args[1])
	outSlice := e.temp()
	// Fast path: `forEach(range(from, to), (i) => ...)` — zero range slice allocation.
	itemsNode := plain(args[0])
	if itemsNode.kind == kCall && itemsNode.kids[0].kind == kIdentifier && itemsNode.kids[0].text == "range" && e.env["range"] == nil && len(callArgs(itemsNode)) == 2 {
		rargs := callArgs(itemsNode)
		fromCode, _ := e.expr(rargs[0], intType)
		toCode, _ := e.expr(rargs[1], intType)
		fromV, toV, idxV := e.temp(), e.temp(), e.temp()
		e.line("%s, %s := %s, %s", fromV, toV, fromCode, toCode)
		e.line("%s := make([]%s, rt.Span(%s, %s))", outSlice, elemRet, fromV, toV)
		e.scope(func() {
			var body string
			elemVar := e.temp()
			body = e.capture(func() {
				if len(p.params) > 0 {
					e.out.WriteString(e.bindParam(p.params[0], fromV, intType))
				}
				e.line("var %s %s", elemVar, elemRet)
				e.runBranches(p.body, elemRet, elemVar)
				e.line("%s[%s] = %s", outSlice, idxV, elemVar)
			})
			e.line("for %s := 0; %s < %s; %s, %s = %s+1, %s+1 {\nrt.Check(ctx__)\n%s}",
				idxV, fromV, toV, fromV, idxV, fromV, idxV, body)
		})
		res := e.temp()
		e.line("%s := rt.List[%s]{Items: %s}\n_ = %s", res, elemRet, outSlice, res)
		return res, of(tList, elemRet), true
	}
	itemsCode, itemsT := e.expr(args[0], nil)
	if itemsT.K != tList {
		return "", nil, false
	}
	srcV, idxV, itemV := e.temp(), e.temp(), e.temp()
	e.line("%s := %s", srcV, itemsCode)
	e.line("%s := make([]%s, len(%s.Items))", outSlice, elemRet, srcV)
	e.scope(func() {
		elemVar := e.temp()
		body := e.capture(func() {
			if len(p.params) > 0 {
				e.out.WriteString(e.bindParam(p.params[0], itemV, itemsT.elem()))
			}
			e.line("var %s %s", elemVar, elemRet)
			e.runBranches(p.body, elemRet, elemVar)
			e.line("%s[%s] = %s", outSlice, idxV, elemVar)
		})
		e.line("for %s, %s := range %s.Items {\nrt.Check(ctx__)\n_ = %s\n%s}", idxV, itemV, srcV, itemV, body)
	})
	res := e.temp()
	e.line("%s := rt.List[%s]{Items: %s}\n_ = %s", res, elemRet, outSlice, res)
	return res, of(tList, elemRet), true
}

func isChain(n *node) bool {
	_, _, ok := chain(n)
	return ok
}

func (e *emitter) chooseArmsChain(n *node, body func(arrow)) {
	value, arms, _ := chain(n)
	e.chooseArms(value, arms, body)
}
