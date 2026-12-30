// Recursion through `andThen`. An IO is a function, so each step of `x.andThen(() => f())`
// that is run from inside the previous one costs a stack frame, and a long-running loop
// would overflow. Such functions are written as one IO holding a `for` loop.
package main

import (
	"fmt"
	"slices"
	"strings"
)

// bindsThrough reports that one of names is called as the last step of a chain of
// `andThen`, looking through conditions, matches and blocks. under says we are inside one.
func bindsThrough(n *node, names []string, under bool) bool {
	switch n.kind {
	case kParen:
		return bindsThrough(n.kids[0], names, under)
	case kConditional:
		return bindsThrough(n.kids[2], names, under) || bindsThrough(n.kids[4], names, under)
	case kBlock:
		for _, s := range n.kids {
			if s.kind == kReturn && bindsThrough(s.kids[0], names, under) {
				return true
			}
		}
	case kCall:
		if _, arms, ok := chain(n); ok {
			return slices.ContainsFunc(arms, func(a choiceArm) bool {
				return a.fn.kind == kArrowFn && bindsThrough(parts(a.fn).body, names, under)
			})
		}
		callee := n.kids[0]
		if _, _, args, ok := isCall(n, "andThen"); ok && len(args) == 1 && args[0].kind == kArrowFn {
			return bindsThrough(parts(args[0]).body, names, true)
		}
		if callee.kind != kIdentifier {
			return false
		}
		if callee.text == "__io" && callArgs(n)[0].kind == kFunctionExpr {
			statements := doStatements(n)
			last := yielded(statements[len(statements)-1])
			return last != nil && bindsThrough(last, names, true)
		}
		if callee.text == "match" {
			for _, a := range callArgs(n)[1].kids {
				fn := a.kids[len(a.kids)-1]
				if fn.kind == kArrowFn && bindsThrough(parts(fn).body, names, under) {
					return true
				}
			}
			return false
		}
		if under {
			if slices.Contains(names, callee.text) {
				return true
			}
		}
	}
	return false
}

// step writes the statements of one turn of an IO loop: every path ends by returning the
// IO's outcome or by setting up the next turn.
func (e *emitter) step(n *node, d dest) {
	switch n.kind {
	case kParen:
		e.step(n.kids[0], d)
		return
	case kConditional:
		cond, _ := e.expr(n.kids[0], simple(tBool))
		e.line("if %s {", cond)
		e.scope(func() { e.step(n.kids[2], d) })
		e.line("} else {")
		e.scope(func() { e.step(n.kids[4], d) })
		e.line("}")
		return
	case kBlock:
		e.scope(func() {
			for _, s := range n.kids {
				switch s.kind {
				case kVarStmt:
					e.local(s)
				case kReturn:
					e.step(s.kids[0], d)
				case kExprStmt:
					e.fail(s, "a block holds `const` and `return`")
				}
			}
		})
		return
	case kCall:
		if value, arms, ok := chain(n); ok {
			e.chooseArms(value, arms, func(p arrow) { e.step(p.body, d) })
			return
		}
		callee := n.kids[0]
		if callee.kind == kIdentifier && callee.text == "match" && e.env["match"] == nil {
			e.match(n, of(tIO, d.io), d)
			return
		}
		if callee.kind == kIdentifier && callee.text == "__io" && bindsThrough(n, e.self.names(), false) {
			statements := doStatements(n)
			e.scope(func() {
				for _, s := range statements[:len(statements)-1] {
					e.doStatement("io", s)
				}
				e.step(yielded(statements[len(statements)-1]), d)
			})
			return
		}
		// C13: require e.isTop(callee.text) so a shadowed parameter never jumps into an IO loop!
		if callee.kind == kIdentifier && e.self.has(callee.text) && e.isTop(callee.text) {
			e.tailCall(n)
			return
		}
		if recv, _, args, ok := isCall(n, "andThen"); ok && len(args) == 1 && args[0].kind == kArrowFn && bindsThrough(n, e.self.names(), false) {
			value, t := e.run(recv)
			p := parts(args[0])
			e.scope(func() {
				if len(p.params) > 0 {
					e.line("%s", e.bindParam(p.params[0], value, t))
				}
				e.step(p.body, d)
			})
			return
		}
	}
	if e.opt.fuse {
		e.intoDirectIO(n, d.io)
		return
	}
	code, got := e.expr(n, of(tIO, d.io))
	e.line("return (%s)(ctx__)", e.coerce(code, got, of(tIO, d.io)))
}

// loopBody wraps the turns of a loop in an IO. state are the variables that hold the
// arguments between turns; they are copied when the IO starts, so it can run twice.
func (e *emitter) loopBody(result *Type, state, from []string, turns string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "return rt.IO[%s](func(ctx__ rt.Env) (%s, any) {\n", result, result)
	if len(state) > 0 {
		fmt.Fprintf(&b, "%s := %s\n", strings.Join(state, ", "), strings.Join(from, ", "))
	}
	fmt.Fprintf(&b, "for {\nrt.Check(ctx__)\n%s}\n})\n", replaceSentinels(turns, map[string]string{"§zero§": "*new(" + result.String() + ")"}))
	return b.String()
}
