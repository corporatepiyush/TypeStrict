// Method calls: what each one becomes depends on the receiver's type.
package main

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var mathematics = map[string]bool{"sqrt": true, "abs": true, "floor": true, "ceil": true, "round": true, "trunc": true,
	"sin": true, "cos": true, "tan": true, "asin": true, "acos": true, "atan": true, "exp": true, "log": true,
	"pow": true, "atan2": true, "min": true, "max": true}

var textFunctions = map[string]struct {
	goName string
	ret    *Type
}{
	"length": {"rt.Length", named(tInt, "Int")}, "contains": {"rt.Contains", simple(tBool)},
	"split": {"rt.Split", of(tList, simple(tString))}, "trim": {"rt.Trim", simple(tString)},
	"parseInt": {"rt.ParseInt", of(tOption, named(tInt, "Int"))}, "parseFloat": {"rt.ParseFloat", of(tOption, simple(tFloat))},
	"toUpperCase": {"rt.Upper", simple(tString)}, "startsWith": {"rt.StartsWith", simple(tBool)},
	"replace":     {"rt.Replace", simple(tString)},
	"toLowerCase": {"rt.Lower", simple(tString)}, "endsWith": {"rt.EndsWith", simple(tBool)},
	"indexOf": {"rt.IndexOf", of(tOption, named(tInt, "Int"))}, "slice": {"rt.Slice", simple(tString)},
}

// method compiles `value.name(args)`, choosing by the value's type.
func (e *emitter) method(n *node, want *Type) (string, *Type) {
	callee, args := n.kids[0], callArgs(n)
	object, name := callee.kids[0], callee.kids[1].text
	if name == "take" && strings.HasPrefix(e.typeString(e.typeOf(object).ID), "Once<") {
		return e.expr(object, want) // erased: the checker has already counted the uses
	}
	if code, t, ok := e.loop(n, object, name, args, want); ok {
		return code, t
	}
	recv, t := e.expr(object, nil)
	if kind, ok := e.ownDictionary(t); ok {
		return e.dictionaryCall(n, kind, recv, name, args, want)
	}
	if t.K == tOpaque && (t.Name == "OptionMonad" || t.Name == "ListMonad") {
		return e.monad(n, t.Name, name, args, want)
	}
	if t.K == tOpaque && e.natives.types[t.Name] {
		return e.native(n, recv+"."+exported(name), args)
	}
	call := func(ret *Type, params ...*Type) (string, *Type) {
		return recv + "." + exported(name) + "(" + e.args(args, params...) + ")", ret
	}
	// withFn writes a method taking one function of the given parameters.
	withFn := func(ret *Type, params ...*Type) (string, *Type) {
		fn, ft := e.lambda(args[0], params, ret)
		return fn, ft
	}
	el := t.elem()
	if name == "unwrap" && t.K != tNewtype { // refinements are erased
		return recv, t
	}
	switch t.K {
	case tStream:
		return e.streamMethod(n, recv, t, name, args, want)
	case tService: // provide(implementation, work)
		impl, _ := e.value(args[0], el)
		work, wt := e.expr(args[1], want)
		return recv + ".Provide(" + impl + ", " + work + ")", wt
	case tNewtype: // wrapping, unwrapping and lifting are all identity
		return e.expr(args[0], nil)
	case tGrammar:
		return e.grammarMethod(n, recv, t, name, args)
	case tRegex:
		return call(of(tOption, el), simple(tString))
	case tInt:
		switch name {
		case "plus": // the bounds are the checker's
			sum := e.checked(n)
			return recv + ".Add(" + e.args(args, intType) + ")", sum
		case "within":
			return recv, e.checked(n)
		}
		if t.Range != "" { // arithmetic leaves the range
			t = intType
		}
		name = strings.TrimPrefix(name, "__") // what the operators are read as
		// Lower semantically identical integer operations directly to native Go operators
		// so Go's SSA backend sees plain comparisons, bitwise ops, shifts, and casts instead
		// of runtime method calls (which consume inlining budget and obscure induction variables).
		// Checked ops (add/sub/mul/div-by-unknown) stay as rt methods here; Stage 2's safeArith
		// pass removes those checks wherever interval/guard proofs show overflow is impossible.
		switch name {
		case "add", "sub", "mul", "addWrapping", "subWrapping", "mulWrapping":
			return call(t, t)
		case "div":
			arg := e.args(args, t)
			// Division by a non-zero compile-time constant cannot divide by zero, and cannot
			// hit MinInt / -1 unless signed and divisor == -1. Native `/` enables Go's
			// magic-multiply and shift strength reduction for `/ 2`, `/ 10`, `/ 256`, etc.
			if k, ok := constIntLiteral(arg); ok && k != 0 && (isUnsignedInt(t.Name) || k != -1) {
				return "(" + recv + " / " + arg + ")", t
			}
			return recv + ".Div(" + arg + ")", t
		case "rem":
			arg := e.args(args, t)
			// Native `%` has identical Go runtime semantics (including MinInt % -1 == 0 and
			// runtime divide-by-zero panic), except literal 0 would be a Go compile error.
			if k, ok := constIntLiteral(arg); !ok || k != 0 {
				return "(" + recv + " % " + arg + ")", t
			}
			return recv + ".Rem(" + arg + ")", t
		case "and":
			return "(" + recv + " & " + e.args(args, t) + ")", t
		case "or":
			return "(" + recv + " | " + e.args(args, t) + ")", t
		case "xor":
			return "(" + recv + " ^ " + e.args(args, t) + ")", t
		case "not":
			return "(^(" + recv + "))", t
		case "min", "max": // of the receiver's own size
			return call(t, t)
		case "abs":
			return call(t)
		case "shiftLeft":
			return call(t, intType)
		case "shiftRight":
			arg := e.args(args, intType)
			// Right-shift by a non-negative literal never overflows Go constant evaluation
			// and clamps at 64 identically to rt.shift(n).
			if k, ok := constIntLiteral(arg); ok && k >= 0 {
				return "(" + recv + " >> " + strconv.FormatInt(min(k, 64), 10) + ")", t
			}
			return recv + ".ShiftRight(" + arg + ")", t
		case "rotateLeft", "rotateRight":
			return call(t, intType)
		case "onesCount":
			return call(intType)
		case "toByte", "toU16", "toU32", "toU64", "toI8", "toI16", "toI32", "toInt", "widen":
			// Widening conversions where fits(from, size) holds can never lose bits or fail
			// Go constant conversion rules, so emit a direct Go type conversion `rt.<size>(x)`.
			// Narrowing/signed-unsigned checked conversions still call `To<Size>Checked()`.
			method, size := conversion(name)
			if fits(t.Name, size) {
				from := t.Name
				if from == "" {
					from = "Int"
				}
				if from == size {
					return recv, named(tInt, size)
				}
				return "rt." + size + "(" + recv + ")", named(tInt, size)
			}
			return recv + "." + method + "Checked()", of(tOption, named(tInt, size))
		case "toByteWrapping", "toU16Wrapping", "toU32Wrapping", "toU64Wrapping", "toI8Wrapping", "toI16Wrapping", "toI32Wrapping", "toIntWrapping":
			method, size := conversion(strings.TrimSuffix(name, "Wrapping"))
			return recv + "." + method + "()", named(tInt, size)
		case "addChecked", "subChecked", "mulChecked":
			return call(of(tOption, t), t)
		case "eq":
			return "(" + recv + " == " + e.args(args, t) + ")", simple(tBool)
		case "lt":
			return "(" + recv + " < " + e.args(args, t) + ")", simple(tBool)
		case "le":
			return "(" + recv + " <= " + e.args(args, t) + ")", simple(tBool)
		case "gt":
			return "(" + recv + " > " + e.args(args, t) + ")", simple(tBool)
		case "ge":
			return "(" + recv + " >= " + e.args(args, t) + ")", simple(tBool)
		case "nonZero", "natural", "positive":
			return call(of(tOption, t))
		case "toFloat":
			return "float64(" + recv + ")", simple(tFloat)
		case "show":
			return call(simple(tString))
		}
	case tString:
		if f, ok := textFunctions[name]; ok {
			param := simple(tString)
			if name == "slice" {
				param = intType
			}
			rest := e.args(args, param)
			if rest != "" {
				rest = ", " + rest
			}
			return f.goName + "(" + recv + rest + ")", f.ret
		}
	case tFloat: // numbers and quantities
		if mathematics[name] {
			passed := recv
			if len(args) > 0 {
				passed += ", " + e.args(args, t)
			}
			return "rt." + exported(name) + "(" + passed + ")", t
		}
		switch name {
		case "toInt":
			return "rt.ToInt(" + recv + ")", of(tOption, intType)
		case "toFixed":
			return "rt.ToFixed(" + recv + ", " + e.args(args, intType) + ")", simple(tString)
		case "add":
			return "(" + recv + " + " + e.args(args, t) + ")", t
		case "sub":
			return "(" + recv + " - " + e.args(args, t) + ")", t
		case "scale":
			return "(" + recv + " * " + e.args(args, t) + ")", t
		case "times":
			return "(" + recv + " * " + e.args(args, t) + ")", t
		case "lt":
			return "(" + recv + " < " + e.args(args, t) + ")", simple(tBool)
		case "per":
			return "(" + recv + " / " + e.args(args, t) + ")", t
		case "value", "unwrap":
			return recv, t
		}
	case tBool:
		if name == "unwrap" {
			return recv, t
		}
	case tOption:
		switch name {
		case "map":
			fn, ft := withFn(nil, el)
			return recv + ".Map(" + fn + ")", of(tOption, ft.Ret)
		case "andThen":
			var ret *Type
			if want != nil && want.K == tOption {
				ret = want
			}
			fn, ft := withFn(ret, el)
			return recv + ".AndThen(" + fn + ")", ft.Ret
		case "orElse":
			return e.orElse(recv, args, el), el
		}
	case tResult:
		switch name {
		case "map":
			fn, ft := withFn(nil, el)
			return recv + ".Map(" + fn + ")", of(tResult, ft.Ret)
		case "andThen":
			var ret *Type
			if want != nil && want.K == tResult {
				ret = want
			}
			fn, ft := withFn(ret, el)
			return recv + ".AndThen(" + fn + ")", ft.Ret
		case "mapError":
			return recv + ".MapError(" + e.errorFn(args[0], simple(tAny)) + ")", t
		}
	case tList:
		return e.listMethod(n, recv, t, name, args, want)
	case tSecret:
		switch name {
		case "reveal":
			return call(el, simple(tString))
		case "matches":
			return call(simple(tBool), el)
		case "map":
			fn, ft := withFn(nil, el)
			return recv + ".Map(" + fn + ")", of(tSecret, ft.Ret)
		}
	case tDict:
		k, v := t.Args[0], t.Args[1]
		switch name {
		case "get":
			return call(of(tOption, v), k)
		case "set":
			return call(t, k, v)
		case "remove":
			return call(t, k)
		case "keys":
			return call(of(tList, k))
		case "size":
			return call(intType)
		case "firstKey", "lastKey":
			return call(of(tOption, k))
		case "floorKey", "ceilingKey":
			return call(of(tOption, k), k)
		case "keysBetween":
			return call(of(tList, k), k, k)
		case "fold":
			var acc *Type
			if want != nil && want.known() {
				acc = want
			} else if c := e.checked(n); c.known() {
				acc = c
			}
			start, st := e.value(args[0], acc)
			step, _ := e.lambda(args[1], []*Type{st, k, v}, st)
			return recv + ".Fold(" + start + ", " + step + ")", st
		}
	case tIO:
		return e.ioMethod(n, recv, t, name, args, want)
	case tSTM:
		switch name {
		case "map":
			fn, ft := withFn(nil, el)
			return recv + ".Map(" + fn + ")", of(tSTM, ft.Ret)
		case "andThen":
			var ret *Type
			if want != nil && want.K == tSTM {
				ret = want
			}
			fn, ft := withFn(ret, el)
			return recv + ".AndThen(" + fn + ")", ft.Ret
		}
	case tRef:
		switch name {
		case "read":
			return call(of(tSTM, el))
		case "write":
			return call(of(tSTM, simple(tUnit)), el)
		case "update":
			fn, _ := withFn(el, el)
			return recv + ".Update(" + fn + ")", of(tSTM, simple(tUnit))
		}
	case tChannel:
		switch name {
		case "send":
			return call(of(tIO, simple(tUnit)), el)
		case "receive":
			return call(of(tIO, of(tOption, el)))
		case "close":
			return call(of(tIO, simple(tUnit)))
		}
	case tFiber:
		if name == "join" {
			return call(of(tIO, el))
		}
	case tSchema:
		switch name {
		case "decode":
			return call(of(tResult, el), named(tOpaque, "Untrusted"))
		case "encode":
			return call(simple(tString), el)
		}
	case tRefinement:
		if name == "parse" {
			return call(of(tOption, el), el)
		}
	case tOpaque:
		switch {
		case t.Name == "Lexer" && name == "token":
			return recv + ".Token(" + e.args(args, simple(tString)) + ")", of(tGrammar, named(tRecord, "rt.Lexeme"))
		case t.Name == "Lexer" && name == "tokens":
			return recv + ".Tokens(" + e.args(args, simple(tString)) + ")", of(tResult, of(tList, named(tRecord, "rt.Lexeme")))
		case t.Name == "Scope" && name == "fork":
			work, wt := e.expr(args[0], nil)
			return recv + ".Fork(" + work + ")", of(tIO, of(tFiber, wt.elem()))
		case t.Name == "File" && name == "readBytes":
			return call(of(tIO, named(tOpaque, "Bytes")))
		case t.Name == "File" && (name == "writeBytes" || name == "appendBytes"):
			return call(of(tIO, simple(tUnit)), named(tOpaque, "Bytes"))
		case t.Name == "File" && name == "read":
			return call(of(tIO, named(tOpaque, "Untrusted")))
		case t.Name == "File" && name == "readText":
			return call(of(tIO, simple(tString)))
		case t.Name == "File" && (name == "write" || name == "append"):
			return call(of(tIO, simple(tUnit)), simple(tString))
		case t.Name == "Database" && name == "query":
			return e.query(n, recv, t, args)
		}
	case tDerived, tOrd, tEq, tShow, tRecord, tVariant:
		code, ft := e.property(callee, nil)
		if ft != nil && ft.K == tFunc {
			return code + "(" + e.args(args, ft.Args...) + ")", ft.Ret
		}
	}
	// a function held by a case, called where it stands: `some.value(1)`, `err.error(x)`
	if (t.K == tOption || t.K == tResult || t.K == tUnion) && (name == "value" || name == "error" || t.K == tUnion) {
		if code, ft := e.property(callee, nil); ft != nil && ft.K == tFunc {
			return code + "(" + e.args(args, ft.Args...) + ")", ft.Ret
		}
	}
	return e.fail(n, "no method `%s` on %s", name, t)
}

// errorFn writes a handler of typed errors as a function of `any`.
// Handles both inline arrow literals (`(e) => ...`) and non-literal function values
// (e.g. a function parameter or top-level function passed to `r.mapError(f)`).
func (e *emitter) errorFn(fn *node, ret *Type) string {
	fn = unparen(fn)
	if fn.kind != kArrowFn {
		code, ft := e.value(fn, nil)
		if ft != nil && ft.K == tFunc {
			arg := "failure__e"
			if len(ft.Args) > 0 && ft.Args[0].known() && ft.Args[0].K != tAny {
				arg = "failure__e.(" + ft.Args[0].String() + ")"
			}
			result := ret
			if result == nil || !result.known() {
				result = ft.Ret
			}
			if result == nil || !result.known() {
				result = simple(tAny)
			}
			return fmt.Sprintf("func(failure__e any) %s { return (%s)(%s) }", result, code, arg)
		}
	}
	p := parts(fn)
	var et *Type
	if len(p.params) > 0 {
		et = e.choose(p.params[0].kids[0], nil)
		if len(p.params[0].kids) > 1 {
			et = e.annotation(p.params[0].kids[1])
		}
	}
	var out string
	outer := e.self
	e.self = nil
	e.scope(func() {
		if ret == nil || !ret.known() {
			if et.known() && len(p.params) > 0 && p.params[0].kids[0].kind == kIdentifier {
				e.env[p.params[0].kids[0].text] = et
			}
			ret = e.bodyType(p.body)
			if ret.K == tUnknown {
				ret = simple(tAny)
			}
		}
		result := ret
		body := e.capture(func() {
			if len(p.params) > 0 {
				if et.known() && et.K != tAny {
					e.line("%s", e.bindParam(p.params[0], "failure__e.("+et.String()+")", et))
				} else {
					e.line("%s", e.bindParam(p.params[0], "failure__e", simple(tAny)))
				}
			}
			e.into(p.body, result, toReturn)
		})
		out = fmt.Sprintf("func(failure__e any) %s {\n%s}", result, body)
	})
	e.self = outer
	return out
}

// ioMethod compiles `map`, `andThen` and the like on an effect, fusing chains into one step.
func (e *emitter) ioMethod(n *node, recv string, t *Type, name string, args []*node, want *Type) (string, *Type) {
	// Where a chain is not fused, its functions are still made when the effect runs, so that
	// they carry the context it runs in.
	fuses := e.opt.fuse && (name == "andThen" || name == "map")
	if !fuses && (name == "map" || name == "andThen" || name == "recover" || name == "mapError") {
		var out *Type
		var code string
		pre := e.capture(func() { code, out = e.ioCombinator(n, recv, t, name, args, want) })
		return fmt.Sprintf("rt.Deferred(func(ctx__ rt.Env) %s {\n%sreturn %s\n})", out, pre, code), out
	}
	return e.ioCombinator(n, recv, t, name, args, want)
}

// ioCombinator compiles the effects that run other effects: retries, resources and concurrency.
func (e *emitter) ioCombinator(n *node, recv string, t *Type, name string, args []*node, want *Type) (string, *Type) {
	if e.opt.fuse && (name == "andThen" || name == "map") {
		return e.fused(n, want)
	}
	el := t.elem()
	switch name {
	case "map":
		var ret *Type
		if want != nil && want.K == tIO && want.elem().known() {
			ret = want.elem()
		}
		fn, ft := e.lambda(args[0], []*Type{el}, ret)
		return recv + ".Map(" + fn + ")", of(tIO, ft.Ret)
	case "andThen":
		var ret *Type
		if out := e.ioOf(n, want); out.known() && !vague(out) {
			ret = of(tIO, out)
		}
		fn, ft := e.lambda(args[0], []*Type{el}, ret)
		return recv + ".AndThen(" + fn + ")", ft.Ret
	case "mapError":
		return recv + ".MapError(" + e.errorFn(args[0], simple(tAny)) + ")", t
	case "recover":
		out := el
		if x := e.ioOf(n, want); x.known() {
			out = x
		}
		// what never gives a value, as `fail` or a server, is written as giving `Unit`: retyped
		// to what the handler gives, the only way the two can differ
		if (el.K == tNever || el.K == tUnit) && out.known() && out.K != tNever && out.K != tUnit {
			recv = "rt.Retype[" + out.String() + "](" + recv + ")"
		} else if el.known() && out.known() && !same(el, out) { // `{ status, body }` where a `Response` is given
			recv = e.coerce(recv, t, of(tIO, out))
		}
		return recv + ".Recover(" + e.errorFn(args[0], of(tIO, out)) + ")", of(tIO, out)
	case "attempt":
		return "rt.Attempt(" + recv + ")", of(tIO, of(tResult, el))
	}
	return e.fail(n, "no IO method `%s`", name)
}

// listMethod compiles list operations, to plain loops where that avoids a closure call.
func (e *emitter) listMethod(n *node, recv string, t *Type, name string, args []*node, want *Type) (string, *Type) {
	el := t.elem()
	call := func(ret *Type, params ...*Type) (string, *Type) {
		return recv + "." + exported(name) + "(" + e.args(args, params...) + ")", ret
	}
	fnOf := func(ret *Type, params ...*Type) (string, *Type) { return e.lambda(args[0], params, ret) }
	switch name {
	case "len":
		return call(intType)
	case "get":
		if len(args) == 1 && e.checked(args[0]).K == tInt && strings.HasPrefix(e.typeString(e.typeOf(args[0]).ID), "Fin") {
			return recv + ".Items[" + e.args(args, intType) + "]", el
		}
		return call(of(tOption, el), intType)
	case "check":
		return "rt.CheckIndex(" + recv + ", " + e.args(args, intType) + ")", of(tOption, intType)
	case "at":
		return call(el, intType)
	case "nth": // of a `Vec`: the checker has proved the index
		if at := unparen(args[0]); at.kind == kNumber {
			return recv + ".Items[" + at.text + "]", el
		}
		index, _ := e.expr(unparen(args[0]), intType)
		return recv + ".Items[" + index + "]", el
	case "toList":
		return recv, t
	case "sameLength":
		return "rt.SameLength(" + recv + ", " + e.args(args, nil) + ")", of(tOption, t)
	case "append":
		return call(t, el)
	case "concat":
		return call(t, t)
	case "take", "drop", "removeAt":
		return call(t, intType)
	case "swap":
		return call(t, intType, intType)
	case "dropLast":
		return call(t)
	case "update":
		change, _ := e.lambda(args[1], []*Type{el}, el)
		index, _ := e.value(args[0], intType)
		return recv + ".Update(" + index + ", " + change + ")", t
	case "set", "insertAt":
		return call(t, intType, el)
	case "reverse":
		return call(t)
	case "head":
		return call(el)
	case "last":
		return call(of(tOption, el))
	case "sum":
		if code, ok := e.dot(n, el); ok {
			return code, el
		}
		if el.K == tFloat {
			return "rt.SumFloats(" + recv + ")", el
		}
		return "rt.SumInts(" + recv + ")", intType
	case "minimum", "maximum":
		return "rt." + exported(name) + "(" + recv + ")", of(tOption, el)
	case "mean":
		return "rt.Mean(" + recv + ")", of(tOption, el)
	case "sorted":
		if el.K == tFloat || el.K == tString || el.K == tInt {
			return "rt.SortedNumbers(" + recv + ")", t
		}
		compare, ok := e.comparer(el, map[string]bool{})
		if !ok {
			return e.fail(n, "a `%s` has no order of its own; use `sortBy` with one", e.typeString(e.typeOf(n.kids[0].kids[0]).ID))
		}
		return recv + ".SortBy(" + e.once("rt.DeriveBy["+el.String()+"]("+compare+").Ord()") + ")", t
	case "runningSum":
		if el.K == tFloat {
			return "rt.RunningSumFloats(" + recv + ")", t
		}
		return "rt.RunningSumInts(" + recv + ")", t
	case "zipWith":
		other, ot := e.expr(args[0], nil)
		var ret *Type
		if c := e.checked(n); c.K == tList && c.elem().known() {
			ret = c.elem()
		}
		fn, ft := e.lambda(args[1], []*Type{el, ot.elem()}, ret)
		return "rt.ZipWith(" + recv + ", " + other + ", " + fn + ")", of(tList, ft.Ret)
	case "histogram":
		return "rt.Histogram(" + recv + ", " + e.args(args, simple(tFloat), simple(tFloat), intType) + ")", of(tList, intType)
	case "count", "takeWhile":
		fn, _ := fnOf(simple(tBool), el)
		ret := intType
		if name == "takeWhile" {
			ret = t
		}
		return recv + "." + exported(name) + "(" + fn + ")", ret
	case "unique":
		if len(args) == 0 {
			order, _ := e.naturalOrder(n, el)
			return recv + ".Unique(" + order + ")", t
		}
		return call(t, of(tOrd, el))
	case "min":
		return call(el, of(tOrd, el))
	case "chunk":
		return "rt.Chunk(" + recv + ", " + e.args(args, intType) + ")", of(tList, t)
	case "groupBy":
		fn, ft := fnOf(nil, el)
		var order string
		if len(args) == 1 {
			order, _ = e.naturalOrder(n, ft.Ret)
		} else {
			order = e.args(args[1:], of(tOrd, ft.Ret))
		}
		return "rt.GroupBy(" + recv + ", " + fn + ", " + order + ")", of(tDict, ft.Ret, t)
	case "enumerate":
		r := e.reg.record([]field{{"index", intType}, {"item", el}}, nil)
		index := fmt.Sprintf("func(i rt.Int, x %s) %s { return %s{Index: i, Item: x} }", el, r, r)
		return "rt.Enumerate(" + recv + ", " + index + ")", of(tList, r)
	case "partition":
		fn, _ := fnOf(simple(tBool), el)
		r := e.reg.record([]field{{"matching", t}, {"rest", t}}, nil)
		pair := fmt.Sprintf("func(a, b %s) %s { return %s{Matching: a, Rest: b} }", t, r, r)
		return "rt.Partition(" + recv + ", " + fn + ", " + pair + ")", r
	case "nonEmpty":
		return call(of(tOption, t))
	case "sortBy":
		return call(t, of(tOrd, el))
	case "max":
		return call(el, of(tOrd, el))
	case "zip":
		other, ot := e.expr(args[0], nil)
		r := e.reg.record([]field{{"first", el}, {"second", ot.elem()}}, nil)
		pair := fmt.Sprintf("func(a %s, b %s) %s { return %s{First: a, Second: b} }", el, ot.elem(), r, r)
		return "rt.Zip(" + recv + ", " + other + ", " + pair + ")", of(tList, r)
	case "map":
		var ret *Type
		if want != nil && want.K == tList && want.elem().known() {
			ret = want.elem()
		}
		fn, ft := fnOf(ret, el)
		return recv + ".Map[" + ft.Ret.String() + "](" + fn + ")", of(tList, ft.Ret)
	case "flatMap":
		fn, ft := fnOf(nil, el)
		return recv + ".FlatMap(" + fn + ")", ft.Ret
	case "filter", "find", "all", "any":
		fn, _ := fnOf(simple(tBool), el)
		ret := map[string]*Type{"filter": t, "find": of(tOption, el), "all": simple(tBool), "any": simple(tBool)}[name]
		return recv + "." + exported(name) + "(" + fn + ")", ret
	case "reduce":
		fn, _ := fnOf(el, el, el)
		return recv + ".Reduce(" + fn + ")", el
	case "fold":
		var acc *Type
		if want.known() {
			acc = want
		} else if c := e.checked(n); c.known() {
			acc = c
		}
		start, st := e.value(args[0], acc)
		fn, _ := e.lambda(args[1], []*Type{st, el}, st)
		return recv + ".Fold[" + st.String() + "](" + start + ", " + fn + ")", st
	}
	return e.fail(n, "no list method `%s`", name)
}

// monad compiles the generic `Option` and list operations used by code written over any monad.
func (e *emitter) monad(n *node, which, name string, args []*node, want *Type) (string, *Type) {
	wrap := tOption
	if which == "ListMonad" {
		wrap = tList
	}
	if name == "pure" {
		code, t := e.expr(args[0], nil)
		if wrap == tOption {
			return "rt.Some(" + code + ")", of(wrap, t)
		}
		return "rt.ListOf(" + code + ")", of(wrap, t)
	}
	value, t := e.expr(args[0], nil)
	fn, ft := e.lambda(args[1], []*Type{t.elem()}, nil)
	switch {
	case name == "map":
		return value + ".Map(" + fn + ")", of(wrap, ft.Ret)
	case wrap == tOption:
		return value + ".AndThen(" + fn + ")", ft.Ret
	}
	return value + ".FlatMap(" + fn + ")", ft.Ret
}

var simpleSchemas = map[string]string{"string": "rt.TextSchema", "rt.Int": "rt.IntSchema", "bool": "rt.BoolSchema", "float64": "rt.FloatSchema"}

// query builds the row type from the schema and the columns the statement names.
// The checker has already validated the statement against that schema.
func (e *emitter) query(n *node, recv string, db *Type, args []*node) (string, *Type) {
	if args[0].kind != kString || len(db.Args) == 0 {
		return e.fail(n, "a query is a literal on a `database<DB>`")
	}
	words := strings.Fields(strings.ReplaceAll(args[0].text, ",", " "))
	from := slices.Index(words, "FROM")
	schema := e.recordByName(db.Args[0].Name)
	if from < 1 || schema == nil {
		return e.fail(n, "cannot read the tables of this database")
	}
	var table *record
	for _, f := range schema.fields {
		if f.ts == words[from+1] {
			table = e.recordByName(f.typ.Name)
		}
	}
	if table == nil {
		return e.fail(n, "unknown table")
	}
	var picked []field
	for _, f := range table.fields {
		if words[1] == "*" || slices.Contains(words[1:from], f.ts) {
			picked = append(picked, f)
		}
	}
	row := e.reg.record(picked, nil)
	var members, columns []string
	for _, f := range picked {
		s, ok := simpleSchemas[f.typ.String()]
		if !ok {
			return e.fail(n, "a column must be text, Int, boolean or number")
		}
		x := exported(f.ts)
		columns = append(columns, strconv.Quote(f.ts))
		members = append(members, fmt.Sprintf("rt.Prop(%q, %s, func(r %s) %s { return r.%s }, func(r *%s, v %s) { r.%s = v })",
			f.ts, s, row, f.typ, x, row, f.typ, x))
	}
	sql, _ := e.expr(args[0], nil)
	params := e.args(args[1:])
	if params != "" {
		params = ", " + params
	}
	reads := e.once(fmt.Sprintf("rt.ObjectSchema[%s](%s)", row, strings.Join(members, ", ")))
	named := e.once("[]string{" + strings.Join(columns, ", ") + "}")
	return fmt.Sprintf("rt.Query(%s, %s, %s, %s%s)", recv, sql, reads, named, params), of(tIO, of(tList, row))
}

// streamMethod compiles lazy stream operations, which hold one element at a time.
func (e *emitter) streamMethod(n *node, recv string, t *Type, name string, args []*node, want *Type) (string, *Type) {
	el := t.elem()
	call := func(goName string, ret *Type, params ...string) (string, *Type) {
		return recv + "." + goName + "(" + strings.Join(params, ", ") + ")", ret
	}
	fn := func(node *node, ret *Type, params ...*Type) (string, *Type) {
		code, ft := e.lambda(node, params, ret)
		return code, ft.Ret
	}
	switch name {
	case "map":
		f, out := fn(args[0], nil, el)
		return call("Map", of(tStream, out), f)
	case "filter", "takeWhile":
		f, _ := fn(args[0], simple(tBool), el)
		if len(args) > 1 { // the patience of a filter on an endless stream
			return call(exported(name), t, f, e.args(args[1:], intType))
		}
		return call(exported(name), t, f)
	case "take", "drop":
		return call(exported(name), t, e.args(args, intType))
	case "find":
		f, _ := fn(args[0], simple(tBool), el)
		return call("Find", of(tOption, el), f)
	case "append":
		return call("Append", t, e.args(args, t))
	case "toList":
		return call("ToList", of(tList, el))
	case "fold", "scan":
		var acc *Type
		if name == "fold" && want.known() {
			acc = want
		} else if name == "scan" && want != nil && want.K == tStream && want.elem().known() {
			acc = want.elem()
		}
		start, st := e.value(args[0], acc)
		f, _ := fn(args[1], st, st, el)
		if name == "scan" {
			return call("Scan", of(tStream, st), start, f)
		}
		return call("Fold", st, start, f)
	case "zip":
		other, ot := e.expr(args[0], nil)
		r := e.reg.record([]field{{"first", el}, {"second", ot.elem()}}, nil)
		pair := fmt.Sprintf("func(a %s, b %s) %s { return %s{First: a, Second: b} }", el, ot.elem(), r, r)
		return call("Zip", of(tStream, r), other, pair)
	}
	return e.fail(n, "a stream has no `%s`", name)
}

// dot writes `xs.zipWith(ys, (x, y) => x * y).sum()` as the kernel that multiplies and adds
// in one pass, with no list of the products.
func (e *emitter) dot(sum *node, el *Type) (string, bool) {
	recv, _, args, ok := isCall(sum.kids[0].kids[0], "zipWith")
	if !ok || len(args) != 2 || args[1].kind != kArrowFn {
		return "", false
	}
	f := parts(args[1])
	if len(f.params) != 2 {
		return "", false
	}
	body := plain(f.body)
	var left, right *node
	switch {
	case body.kind == kBinary && body.kids[1].kind == kStar: // floats
		left, right = body.kids[0], body.kids[2]
	case body.kind == kCall && body.kids[0].kind == kPropAccess && body.kids[0].kids[1].text == "__mul": // integers
		left, right = body.kids[0].kids[0], callArgs(body)[0]
	default:
		return "", false
	}
	x, y := f.params[0].kids[0].text, f.params[1].kids[0].text
	named := func(n *node, name string) bool { n = plain(n); return n.kind == kIdentifier && n.text == name }
	if !(named(left, x) && named(right, y) || named(left, y) && named(right, x)) {
		return "", false
	}
	a, at := e.expr(recv, nil)
	if at.K != tList || at.elem().String() != el.String() {
		return "", false
	}
	b, _ := e.expr(args[0], at)
	if el.K == tFloat {
		return "rt.DotFloats(" + a + ", " + b + ")", true
	}
	return "rt.DotInts(" + a + ", " + b + ")", true
}

// constIntLiteral extracts a signed integer constant from a Stage-1 emitted integer
// literal like `rt.Int(42)`, `rt.U32(0xff)`, or `(-rt.Int(1))`.
func constIntLiteral(code string) (int64, bool) {
	s := strings.TrimSpace(code)
	for strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		s = strings.TrimSpace(s[1 : len(s)-1])
	}
	neg := false
	if strings.HasPrefix(s, "-") {
		neg = true
		s = strings.TrimSpace(s[1:])
	}
	if !strings.HasPrefix(s, "rt.") || !strings.HasSuffix(s, ")") {
		return 0, false
	}
	open := strings.IndexByte(s, '(')
	if open < 0 {
		return 0, false
	}
	inner := strings.TrimSpace(s[open+1 : len(s)-1])
	if strings.HasPrefix(inner, "-") {
		neg = !neg
		inner = strings.TrimSpace(inner[1:])
	}
	v, err := strconv.ParseInt(inner, 0, 64)
	if err != nil {
		return 0, false
	}
	if neg {
		return -v, true
	}
	return v, true
}

// isUnsignedInt reports whether an integer type name is unsigned.
func isUnsignedInt(name string) bool {
	return name == "U8" || name == "U16" || name == "U32" || name == "U64"
}

// cheap matches an argument that costs nothing to work out: a constant or a name.
var cheap = regexp.MustCompile(`^(rt\.(Int|Byte|[IU]\d+)\(-?\d+\)|float64\(-?[\d.]+\)|"(\\.|[^"\\])*"|true|false|[A-Za-z_][\w.]*)$`)

// orElse writes `option.orElse(other)`. What stands for the missing value is worked out only
// when the value is missing, as in a lazy language.
func (e *emitter) orElse(recv string, args []*node, el *Type) string {
	var other string
	before := e.capture(func() { other = e.args(args, el) })
	if before == "" && cheap.MatchString(other) {
		return recv + ".OrElse(" + other + ")"
	}
	return fmt.Sprintf("func() %s {\nif o__ := %s; o__.Some {\nreturn o__.Value\n}\n%sreturn %s\n}()", el, recv, before, other)
}
