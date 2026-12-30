// Do-blocks. `yield*` is only ever a whole statement or the whole value of one, so each step
// is a call, a test for failure and a variable: no closures and no generator at run time.
package main

import (
	"fmt"
	"strings"
)

// doStatements returns the statements of the generator a do form was given.
func doStatements(call *node) []*node { return callArgs(call)[0].child(kBlock).kids }

// yielded returns what a statement yields, or nil: `const x = yield* e`, `yield* e`,
// `return yield* e`.
func yielded(s *node) *node {
	var value *node
	switch s.kind {
	case kExprStmt, kReturn:
		value = s.kids[0]
	case kVarStmt:
		d := s.child(kVarDeclList).child(kVarDecl)
		value = d.kids[len(d.kids)-1]
	}
	if value != nil && isIgnore(value) {
		value = callArgs(value)[0]
	}
	if value == nil || value.kind != kYield {
		return nil
	}
	return value.kids[len(value.kids)-1]
}

// await writes one step of a do-block of the given form and returns the variable that holds
// its value. Failure leaves the block at once.
func (e *emitter) await(form string, n *node, want *Type) (string, *Type) {
	checked := e.checked(n)
	switch {
	case form == "option":
		code, t := e.expr(n, nil)
		held, name := e.temp(), e.temp()
		e.line("%s := %s\nif !%s.Some {\nreturn §none§\n}\n%s := %s.Value\n_ = %s", held, code, held, name, held, name)
		return name, t.elem()
	case form == "transaction":
		var w *Type
		if want.known() {
			w = of(tSTM, want)
		}
		code, t := e.expr(n, w)
		name := e.temp()
		e.line("%s := (%s)(tx__s)\n_ = %s", name, code, name)
		return name, t.elem()
	case form == "result" || checked.K == tResult: // a Result may be stepped through in `io`
		code, t := e.expr(n, nil)
		held, name := e.temp(), e.temp()
		leave := "return §zero§, %s.Err"
		if form == "result" {
			leave = "return §err§(%s.Err)"
		}
		e.line("%s := %s\nif %s.IsErr {\n"+leave+"\n}\n%s := %s.Value\n_ = %s", held, code, held, held, name, held, name)
		return name, t.elem()
	}
	if want.known() {
		return e.run(n, want)
	}
	return e.run(n)
}

// stepInside writes the steps that stand inside a larger expression, innermost and leftmost
// first, so that the expression itself then reads them as variables. Nothing else in it can
// act, so doing the steps ahead of it changes nothing.
func (e *emitter) stepInside(form string, n *node) {
	if n == nil || n.kind == kArrowFn || n.kind == kFunctionExpr {
		return
	}
	for _, k := range n.kids {
		e.stepInside(form, k)
	}
	if n.kind == kYield {
		value, t := e.await(form, n.kids[len(n.kids)-1], nil)
		e.stepped[n] = steppedValue{value, t}
	}
}

// doStatement writes every statement of a do-block but the `return`.
func (e *emitter) doStatement(form string, s *node) {
	step := yielded(s)
	if step == nil {
		e.stepInside(form, s)
		if s.kind == kVarStmt {
			e.local(s)
			return
		}
		e.fail(s, "a do-block holds `const`, `yield*` and `return`")
		return
	}
	e.stepInside(form, step)
	if s.kind != kVarStmt {
		e.await(form, step, nil)
		return
	}
	d := s.child(kVarDeclList).child(kVarDecl)
	pattern := d.kids[0]
	var want *Type
	if len(d.kids) == 3 {
		want = e.annotation(d.kids[1])
	}
	value, t := e.await(form, step, want)
	if want.known() {
		value, t = e.coerce(value, t, want), want
	}
	if patterned(pattern) {
		e.bind(pattern, value, t)
		return
	}
	e.line("%s := %s\n_ = %s", ident(pattern.text), value, ident(pattern.text))
	e.env[pattern.text] = t
}

// doReturn gives the value of the `return` that ends a do-block, already stepped through if
// it was written `return yield* e`.
func (e *emitter) doReturn(form string, s *node, want *Type) (string, *Type) {
	if step := yielded(s); step == nil {
		e.stepInside(form, s)
	} else {
		e.stepInside(form, step)
		if t := e.checked(step); want.known() && t.elem().K == tNever {
			e.await(form, step, nil) // it only ever leaves the block
			return "*new(" + want.String() + ")", want
		}
		value, t := e.await(form, step, want)
		if want.known() {
			return e.coerce(value, t, want), want
		}
		return value, t
	}
	if want.known() {
		return e.value(s.kids[0], want)
	}
	return e.expr(s.kids[0], nil)
}

// do writes a whole do form as an expression.
func (e *emitter) do(n *node, form string, want *Type) (string, *Type) {
	wrapper := map[string]kind{"io": tIO, "result": tResult, "option": tOption, "transaction": tSTM}[form]
	var out *Type
	if want != nil && want.K == wrapper && want.elem().known() {
		out = want.elem()
	} else if t := e.checked(n); t.K == wrapper && t.elem().known() && t.elem().K != tNever {
		out = t.elem()
	}
	statements := doStatements(n)
	outer := e.self
	e.self = nil
	var result *Type
	body := e.capture(func() {
		e.scope(func() {
			for _, s := range statements[:len(statements)-1] {
				e.doStatement(form, s)
			}
			value, t := e.doReturn(form, statements[len(statements)-1], out)
			result = t
			switch form {
			case "io":
				e.line("return %s, nil", value)
			case "result":
				e.line("return rt.Ok[%s](%s)", t, value)
			case "option":
				e.line("return rt.Some[%s](%s)", t, value)
			default:
				e.line("return %s", value)
			}
		})
	})
	e.self = outer
	// early exits were written before the result type was known; replace sentinels via
	// go/scanner so user string literals containing `§zero§` etc. are never corrupted (C8).
	body = replaceSentinels(body, map[string]string{
		"§zero§": "*new(" + result.String() + ")",
		"§err§":  "rt.Err[" + result.String() + "]",
		"§none§": "rt.None[" + result.String() + "]()",
	})
	t := result.String()
	switch form {
	case "io":
		return fmt.Sprintf("rt.IO[%s](func(ctx__ rt.Env) (%s, any) {\n%s})", t, t, body), of(tIO, result)
	case "result":
		return fmt.Sprintf("func() rt.Result[%s] {\n%s}()", t, body), of(tResult, result)
	case "option":
		return fmt.Sprintf("func() rt.Option[%s] {\n%s}()", t, body), of(tOption, result)
	}
	return fmt.Sprintf("rt.STM[%s](func(tx__s *rt.Tx) %s {\n%s})", t, t, body), of(tSTM, result)
}

// failing reports a call that writes a `result` or `option` block, and which.
func failing(callee *node) (string, bool) {
	form := strings.TrimPrefix(callee.text, "__")
	return form, callee.kind == kIdentifier && (callee.text == "__result" || callee.text == "__option")
}

// inline writes a `result` or `option` block whose last step is a tail call straight into the
// function's loop, so that the call is a jump and a deep recursion needs no stack.
func (e *emitter) inline(n *node, form string, want *Type) {
	statements := doStatements(n)
	body := e.capture(func() {
		e.scope(func() {
			for _, s := range statements[:len(statements)-1] {
				e.doStatement(form, s)
			}
			last := yielded(statements[len(statements)-1])
			e.stepInside(form, last)
			e.into(last, want, toReturn)
		})
	})
	t := want.elem().String()
	// a block of its own, so that its names may repeat the function's parameters
	e.line("{\n%s}", replaceSentinels(body, map[string]string{
		"§zero§": "*new(" + t + ")",
		"§err§":  "rt.Err[" + t + "]",
		"§none§": "rt.None[" + t + "]()",
	}))
}
