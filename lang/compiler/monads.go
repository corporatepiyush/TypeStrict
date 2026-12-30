// Kinds and monads a program declares. `interface StateKind extends OwnKind { readonly out:
// State<this["arg"]> }` names a type constructor, and the one `Monad<StateKind>` constant is its
// instance, as a type has one instance in Haskell. The constant becomes a Go type of its own with
// generic methods, so no value is boxed and code generic over `Monad<F>` is specialised to it.
package main

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

const kindExample = "`interface StateKind extends OwnKind { readonly out: State<this[\"arg\"]> }`"

var kindShape = regexp.MustCompile(`(?s)^(?:export )?interface (\w+) extends OwnKind \{\s*(?:readonly )?out: ([A-Za-z_]\w*<[^;{}]*>);?\s*\}$`)

var dictionaryShape = regexp.MustCompile(`^(Monad|Functor)<(\w+)>$`)

// readKind takes apart a kind's declaration: its name, and the type it gives with `__arg` where
// the argument goes.
func readKind(source string) (name, out string, ok bool) {
	m := kindShape.FindStringSubmatch(source)
	if m == nil || !strings.Contains(m[2], `this["arg"]`) {
		return "", "", false
	}
	return m[1], strings.ReplaceAll(m[2], `this["arg"]`, "__arg"), true
}

// applied is the type a program's kind gives for an argument.
func (r *registry) applied(kind string, argument *Type) *Type {
	return r.resolve(parseType(r.kinds[kind]), map[string]*Type{"__arg": argument})
}

// dictionaryType is the Go type of a kind's one dictionary.
func dictionaryType(kind string) string { return kind + "__monad" }

// ownDictionary says which of the program's kinds a value is the dictionary of.
func (e *emitter) ownDictionary(t *Type) (string, bool) {
	kind, ok := strings.CutSuffix(t.Name, "__monad")
	return kind, ok && t.K == tRecord && e.reg.kinds[kind] != ""
}

// dictionaryKind says which kind a value of this type is the dictionary of, or nil.
func (e *emitter) dictionaryKind(t *Type) *Type {
	if t == nil {
		return nil
	}
	if kind, ok := e.ownDictionary(t); ok {
		return named(tKind, kind)
	}
	if which, ok := strings.CutSuffix(t.Name, "Monad"); ok && t.K == tOpaque {
		return named(tKind, which)
	}
	return nil
}

// kindNamed finds the kind a dictionary's printed type is for.
func (e *emitter) kindNamed() *regexp.Regexp {
	names := append([]string{"OptionKind", "ListKind", "IdKind"}, slices.Sorted(maps.Keys(e.reg.kinds))...)
	return regexp.MustCompile(`\b(` + strings.Join(names, "|") + `)\b`)
}

// dictionaryOf reports a constant that is the dictionary of one of the program's kinds.
func (e *emitter) dictionaryOf(d *node) (word, kind string, ok bool) {
	if len(d.kids) != 3 {
		return "", "", false
	}
	m := dictionaryShape.FindStringSubmatch(e.sourceOf(d.kids[1]))
	if m == nil || e.reg.kinds[m[2]] == "" {
		return "", "", false
	}
	return m[1], m[2], true
}

// declareDictionary makes the constant known, before any function that uses it is written.
// When `word == "Monad"` and `e.opt.fuse` is enabled, it also structurally detects
// `State<S, A>` monads early so every top-level `Do(stateMonad, ...)` lowers directly.
func (e *emitter) declareDictionary(d *node, word, kind string) {
	name := d.kids[0].text
	if other := e.monads[kind]; other != "" {
		e.fail(d, "`%s` already has its dictionary, `%s`: a kind has one, as a type has one instance", kind, other)
		return
	}
	e.monads[kind] = name
	e.env[name] = named(tRecord, dictionaryType(kind))
	if word == "Monad" && e.opt.fuse {
		if value := d.kids[len(d.kids)-1]; value.kind == kObjectLit {
			pureFn := objLiteralProp(value, "pure")
			andThenFn := objLiteralProp(value, "andThen")
			if pureFn != nil && andThenFn != nil {
				if spec := e.detectStateMonad(kind, pureFn, andThenFn); spec != nil {
					e.stateKinds[kind] = spec
				}
			}
		}
	}
}

// stateMonadSpec describes a user-declared OwnKind monad whose `pure` and `andThen`
// implementations are structurally verified to be standard State<S, A> threading:
//
//	type State<A> = { readonly <run>: (s: S) => { readonly <value>: A; readonly <next>: S } }
//	pure(v)       = { <run>: (s) => ({ <value>: v, <next>: s }) }
//	andThen(m, f) = { <run>: (s) => { const r = m.<run>(s); return f(r.<value>).<run>(r.<next>); } }
//
// Knowing this law statically lets Stage 1 lower `Do(stateMonad, ...)` into a single flat
// state-threading closure instead of N nested `AndThen` closures, which Stage 2 `directState`
// then splits into zero-allocation direct-style `f__srun` workers.
type stateMonadSpec struct {
	runTS, runGo   string
	valTS, valGo   string
	nextTS, nextGo string
	stateType      *Type
	pairType       *Type // uninstantiated Pair[A] with tParam("A")
}

// writeDictionary writes the dictionary's functions as generic methods.
func (e *emitter) writeDictionary(d *node, word, kind string) {
	value := d.kids[len(d.kids)-1]
	if value.kind != kObjectLit {
		e.fail(value, "write the functions of a `%s` here: `{ map: ..., pure: ..., andThen: ... }`", word)
		return
	}
	a, b := named(tParam, "A"), named(tParam, "B")
	held := func(x *Type) *Type { return e.reg.applied(kind, x) }
	takes := func(from, to *Type) *Type { return &Type{K: tFunc, Args: []*Type{from}, Ret: to} }
	methods := map[string]struct {
		typeParams string
		args       []*Type
		ret        *Type
	}{
		"map":     {"[A, B any]", []*Type{held(a), takes(a, b)}, held(b)},
		"pure":    {"[A any]", []*Type{a}, held(a)},
		"andThen": {"[A, B any]", []*Type{held(a), takes(a, held(b))}, held(b)},
	}
	wanted := []string{"map", "pure", "andThen"}
	if word == "Functor" {
		wanted = []string{"map"}
	}
	name, goType := d.kids[0].text, dictionaryType(kind)
	fmt.Fprintf(&e.decls, "type %s struct{}\n\nvar %s %s\n\n", goType, ident(name), goType)
	for _, p := range value.kids {
		if p.kind != kPropAssign {
			e.fail(p, "name each function and write it here: `map: (value, f) => ...`")
			continue
		}
		field, fn := p.kids[0].text, p.kids[len(p.kids)-1]
		m, known := methods[field]
		switch {
		case !known || !slices.Contains(wanted, field):
			e.fail(p, "a `%s` has no `%s`", word, field)
		case fn.kind == kArrowFn && len(parts(fn).typeParams) > 0:
			e.fail(fn, "write `%s` here as an arrow, leaving its types to be worked out", field)
		case fn.kind != kArrowFn && (fn.kind != kIdentifier || e.tops[fn.text] == nil):
			e.fail(fn, "`%s` is an arrow written here, or the name of a function declared with `const`", field)
		default:
			wanted = slices.DeleteFunc(wanted, func(w string) bool { return w == field })
			// Emit arrow-defined dictionary methods directly without a redundant
			// `return func(p...) { ... }(given__0, ...)` wrapper IIFE so Go can inline them.
			if fn.kind == kArrowFn && len(parts(fn).params) == len(m.args) {
				arr := parts(fn)
				savedTP, savedSelf := e.tparam, e.self
				e.tparam, e.self = map[string]*Type{"A": a, "B": b}, nil
				var params []string
				var body string
				e.scope(func() {
					var unpack strings.Builder
					for i, param := range arr.params {
						pname, stmts := e.parameter(param, m.args[i])
						unpack.WriteString(stmts)
						params = append(params, pname+" "+m.args[i].String())
					}
					body = unpack.String() + e.capture(func() { e.into(arr.body, m.ret, toReturn) })
				})
				e.tparam, e.self = savedTP, savedSelf
				fmt.Fprintf(&e.decls, "func (%s) %s%s(%s) %s {\n%s}\n\n", goType, exported(field), m.typeParams, withContext(params), m.ret, body)
				continue
			}
			var code, context string
			if fn.kind == kArrowFn {
				saved := e.tparam
				e.tparam = map[string]*Type{"A": a, "B": b}
				code, _ = e.lambda(fn, m.args, m.ret)
				e.tparam = saved
			} else { // a function of the program, which is given the context first
				code, context = ident(fn.text), "ctx__, "
			}
			var params, names []string
			for i, t := range m.args {
				names = append(names, fmt.Sprintf("given__%d", i))
				params = append(params, names[i]+" "+t.String())
			}
			fmt.Fprintf(&e.decls, "func (%s) %s%s(%s) %s {\nreturn %s(%s)\n}\n\n", goType, exported(field), m.typeParams, withContext(params), m.ret, code, context+strings.Join(names, ", "))
		}
	}
	if len(wanted) > 0 {
		e.fail(value, "this `%s` has no `%s`", word, strings.Join(wanted, "`, `"))
		return
	}
}

func unwrapParenNode(n *node) *node {
	for n != nil && n.kind == kParen && len(n.kids) > 0 {
		n = n.kids[0]
	}
	return n
}

func singleRetExprNode(body *node) *node {
	body = unwrapParenNode(body)
	if body == nil {
		return nil
	}
	if body.kind == kBlock {
		if len(body.kids) == 1 && body.kids[0].kind == kReturn && len(body.kids[0].kids) == 1 {
			return unwrapParenNode(body.kids[0].kids[0])
		}
		return nil
	}
	return body
}

func objLiteralProp(obj *node, name string) *node {
	obj = unwrapParenNode(obj)
	if obj == nil || obj.kind != kObjectLit {
		return nil
	}
	for _, p := range obj.kids {
		switch p.kind {
		case kPropAssign:
			if len(p.kids) >= 2 && p.kids[0].text == name {
				return unwrapParenNode(p.kids[len(p.kids)-1])
			}
		case kShorthand:
			if len(p.kids) >= 1 && p.kids[0].text == name {
				return p.kids[0]
			}
		}
	}
	return nil
}

func simpleParamNames(a arrow) ([]string, bool) {
	out := make([]string, len(a.params))
	for i, p := range a.params {
		if len(p.kids) == 0 || p.kids[0].kind != kIdentifier {
			return nil, false
		}
		out[i] = p.kids[0].text
	}
	return out, true
}

func isPropAccessOf(n *node, objName, propName string) bool {
	n = unwrapParenNode(n)
	return n != nil && n.kind == kPropAccess && len(n.kids) == 2 &&
		unwrapParenNode(n.kids[0]).kind == kIdentifier && unwrapParenNode(n.kids[0]).text == objName &&
		n.kids[1].text == propName
}

// detectStateMonad structurally verifies whether a user Monad<kind> obeys exact State<S, A>
// laws from its resolved Go type and the AST of its `pure` and `andThen` implementations.
func (e *emitter) detectStateMonad(kind string, pureFn, andThenFn *node) *stateMonadSpec {
	if pureFn.kind != kArrowFn || andThenFn.kind != kArrowFn {
		return nil
	}
	paramA := named(tParam, "A")
	heldA := e.reg.applied(kind, paramA)
	if heldA == nil || heldA.K != tRecord || e.reg.boxed[heldA.Name] {
		return nil
	}
	rec := e.reg.records[heldA.Name]
	if rec == nil || len(rec.fields) != 1 {
		return nil
	}
	runField := rec.fields[0]
	runType := substitute(runField.typ, rec.params, heldA.Args)
	if runType == nil || runType.K != tFunc || len(runType.Args) != 1 || runType.Ret == nil || runType.Ret.K != tRecord || e.reg.boxed[runType.Ret.Name] {
		return nil
	}
	stateType := runType.Args[0]
	if !stateType.known() || hasParam(stateType) {
		return nil
	}
	pairType := runType.Ret
	pairRec := e.reg.records[pairType.Name]
	if pairRec == nil || len(pairRec.fields) != 2 {
		return nil
	}
	var valField, nextField *field
	for i := range pairRec.fields {
		ft := substitute(pairRec.fields[i].typ, pairRec.params, pairType.Args)
		if ft != nil && ft.K == tParam && ft.Name == "A" && valField == nil {
			f := pairRec.fields[i]
			valField = &f
		} else if ft != nil && same(ft, stateType) && nextField == nil {
			f := pairRec.fields[i]
			nextField = &f
		}
	}
	if valField == nil || nextField == nil {
		return nil
	}

	// Verify `pure: (v) => ({ <run>: (s) => ({ <val>: v, <next>: s }) })`.
	pureArr := parts(pureFn)
	pureParams, ok := simpleParamNames(pureArr)
	if !ok || len(pureParams) != 1 {
		return nil
	}
	pureObj := singleRetExprNode(pureArr.body)
	if pureObj == nil || pureObj.kind != kObjectLit || len(pureObj.kids) != 1 {
		return nil
	}
	pureRun := objLiteralProp(pureObj, runField.ts)
	if pureRun == nil || pureRun.kind != kArrowFn {
		return nil
	}
	pureRunArr := parts(pureRun)
	pureRunParams, ok := simpleParamNames(pureRunArr)
	if !ok || len(pureRunParams) != 1 {
		return nil
	}
	purePair := singleRetExprNode(pureRunArr.body)
	if purePair == nil || purePair.kind != kObjectLit || len(purePair.kids) != 2 {
		return nil
	}
	pVal := objLiteralProp(purePair, valField.ts)
	pNext := objLiteralProp(purePair, nextField.ts)
	if pVal == nil || pVal.kind != kIdentifier || pVal.text != pureParams[0] {
		return nil
	}
	if pNext == nil || pNext.kind != kIdentifier || pNext.text != pureRunParams[0] {
		return nil
	}

	// Verify `andThen: (m, f) => ({ <run>: (s) => { const r = m.<run>(s); return f(r.<val>).<run>(r.<next>); } })`.
	atArr := parts(andThenFn)
	atParams, ok := simpleParamNames(atArr)
	if !ok || len(atParams) != 2 {
		return nil
	}
	mName, fName := atParams[0], atParams[1]
	atObj := singleRetExprNode(atArr.body)
	if atObj == nil || atObj.kind != kObjectLit || len(atObj.kids) != 1 {
		return nil
	}
	atRun := objLiteralProp(atObj, runField.ts)
	if atRun == nil || atRun.kind != kArrowFn {
		return nil
	}
	atRunArr := parts(atRun)
	atRunParams, ok := simpleParamNames(atRunArr)
	if !ok || len(atRunParams) != 1 {
		return nil
	}
	sName := atRunParams[0]
	if atRunArr.body == nil || atRunArr.body.kind != kBlock || len(atRunArr.body.kids) != 2 {
		return nil
	}
	// Statement 0: `const r = m.<run>(s)`
	st0 := atRunArr.body.kids[0]
	if st0.kind != kVarStmt {
		return nil
	}
	vdl := st0.child(kVarDeclList)
	if vdl == nil || len(vdl.kids) != 1 || vdl.kids[0].kind != kVarDecl {
		return nil
	}
	decl := vdl.kids[0]
	if len(decl.kids) < 2 || decl.kids[0].kind != kIdentifier {
		return nil
	}
	rName := decl.kids[0].text
	callM := unwrapParenNode(decl.kids[len(decl.kids)-1])
	if callM == nil || callM.kind != kCall || len(callArgs(callM)) != 1 || !isPropAccessOf(callM.kids[0], mName, runField.ts) {
		return nil
	}
	argS := unwrapParenNode(callArgs(callM)[0])
	if argS == nil || argS.kind != kIdentifier || argS.text != sName {
		return nil
	}
	// Statement 1: `return f(r.<val>).<run>(r.<next>)`
	st1 := atRunArr.body.kids[1]
	if st1.kind != kReturn || len(st1.kids) != 1 {
		return nil
	}
	retCall := unwrapParenNode(st1.kids[0])
	if retCall == nil || retCall.kind != kCall || len(callArgs(retCall)) != 1 {
		return nil
	}
	if !isPropAccessOf(callArgs(retCall)[0], rName, nextField.ts) {
		return nil
	}
	retCallee := unwrapParenNode(retCall.kids[0])
	if retCallee == nil || retCallee.kind != kPropAccess || len(retCallee.kids) != 2 || retCallee.kids[1].text != runField.ts {
		return nil
	}
	callF := unwrapParenNode(retCallee.kids[0])
	if callF == nil || callF.kind != kCall || len(callArgs(callF)) != 1 {
		return nil
	}
	if unwrapParenNode(callF.kids[0]).kind != kIdentifier || unwrapParenNode(callF.kids[0]).text != fName {
		return nil
	}
	if !isPropAccessOf(callArgs(callF)[0], rName, valField.ts) {
		return nil
	}
	return &stateMonadSpec{
		runTS:     runField.ts,
		runGo:     exported(runField.ts),
		valTS:     valField.ts,
		valGo:     exported(valField.ts),
		nextTS:    nextField.ts,
		nextGo:    exported(nextField.ts),
		stateType: stateType,
		pairType:  pairType,
	}
}

// inside is what a value of the kind holds: the argument that gives its type.
func (e *emitter) inside(kind string, t *Type) *Type {
	bound := map[string]*Type{}
	e.unify(e.reg.applied(kind, named(tParam, "__arg")), t, bound)
	return bound["__arg"]
}

// dictionaryCall writes `dictionary.map`, `.pure` or `.andThen` of a program's kind.
func (e *emitter) dictionaryCall(n *node, kind, recv, name string, args []*node, want *Type) (string, *Type) {
	switch name {
	case "pure":
		var expected *Type
		if want.known() {
			expected = e.inside(kind, want)
		}
		value, t := e.value(args[0], expected)
		return recv + ".Pure(ctx__, " + value + ")", e.reg.applied(kind, t)
	case "map", "andThen":
		value, t := e.expr(args[0], nil)
		held := e.inside(kind, t)
		if held == nil {
			return e.fail(args[0], "cannot work out what this `%s` holds; give it a name with a written type", kind)
		}
		var result *Type
		if want.known() {
			if result = want; name == "map" {
				result = e.inside(kind, want)
			}
		}
		fn, ft := e.lambda(args[1], []*Type{held}, result)
		out := ft.Ret
		if name == "map" {
			out = e.reg.applied(kind, out)
		}
		return recv + "." + exported(name) + "(ctx__, " + value + ", " + fn + ")", out
	}
	return e.fail(n, "a dictionary has `map`, `pure` and `andThen`, not `%s`", name)
}

// monadDo writes `Do(dictionary, function* (bind) { ... })` as nested `andThen`: each step's
// rest is the function handed to it.
func (e *emitter) monadDo(n, dictionary, block *node, want *Type) (string, *Type) {
	recv, t := e.expr(dictionary, nil)
	whole := want
	if !whole.known() {
		whole = e.checked(n)
	}
	bind := block.child(kParameter)
	if bind == nil {
		return e.fail(block, "take the step's name: `function* (bind) { ... }`")
	}
	var andThen func(value, fn string) string
	var pure func(value string) string
	var holds func(t *Type) *Type
	var inner *Type
	kind, own := e.ownDictionary(t)
	switch {
	case own:
		andThen = func(value, fn string) string { return recv + ".AndThen(ctx__, " + value + ", " + fn + ")" }
		pure = func(value string) string { return recv + ".Pure(ctx__, " + value + ")" }
		holds = func(t *Type) *Type { return e.inside(kind, t) }
		inner = holds(whole)
	case t.Name == "OptionMonad" || t.Name == "ListMonad":
		method, make := ".AndThen(", "rt.Some("
		if t.Name == "ListMonad" {
			method, make = ".FlatMap(", "rt.ListOf("
		}
		andThen = func(value, fn string) string { return value + method + fn + ")" }
		pure = func(value string) string { return make + value + ")" }
		holds = func(t *Type) *Type { return t.elem() }
		inner = whole.elem()
	default:
		return e.fail(dictionary, "`Do` takes a `Monad` here")
	}
	statements := block.child(kBlock).kids
	// step is the value a `yield* bind(value)` takes apart, and what it holds
	step := func(y *node) (string, *Type) {
		if y.kind != kCall || y.kids[0].text != bind.kids[0].text || len(callArgs(y)) != 1 {
			return e.fail(y, "a step is written `yield* %s(value)`", bind.kids[0].text)
		}
		value, t := e.expr(callArgs(y)[0], nil)
		held := holds(t)
		if held == nil {
			return e.fail(y, "cannot work out what this step gives; name the value with a written type")
		}
		return value, held
	}
	// Direct-style monad lowering (`Wave 12A`): eliminate nested `.AndThen`/`.FlatMap`
	// closure chains for `OptionMonad`, `ListMonad`, and structurally verified `State<S, A>`
	// user monads (leaving `e.self = nil` inside the block so outer TCO state never leaks).
	if e.opt.fuse && inner != nil && inner.known() {
		bindVar := func(s *node, src string, held *Type) {
			if s.kind != kVarStmt {
				e.line("_ = %s", src)
				return
			}
			d := s.child(kVarDeclList).child(kVarDecl)
			if pattern := d.kids[0]; patterned(pattern) {
				e.bind(pattern, src, held)
			} else {
				e.line("%s := %s\n_ = %s", ident(pattern.text), src, ident(pattern.text))
				e.env[pattern.text] = held
			}
		}
		switch {
		case t.Name == "OptionMonad":
			outer := e.self
			e.self = nil
			body := e.capture(func() {
				e.scope(func() {
					for i, s := range statements {
						y := yielded(s)
						if loose(s, y) {
							e.fail(s, "write the step on its own first: `const x = yield* %s(...)`", bind.kids[0].text)
							return
						}
						switch {
						case s.kind == kReturn && y != nil:
							value, _ := step(y)
							e.line("return %s", value)
							return
						case s.kind == kReturn:
							value, _ := e.value(s.kids[0], inner)
							e.line("return rt.Some[%s](%s)", inner, value)
							return
						case y == nil && s.kind == kVarStmt:
							e.local(s)
						case y == nil:
							e.fail(s, "a do-block holds `const`, `yield*` and `return`")
							return
						default:
							value, held := step(y)
							tmp := e.temp()
							e.line("%s := %s\nif !%s.Some {\nreturn rt.None[%s]()\n}", tmp, value, tmp, inner)
							bindVar(s, tmp+".Value", held)
						}
						if i == len(statements)-1 {
							e.fail(block, "a do-block ends with `return`")
						}
					}
					if len(statements) == 0 {
						e.fail(block, "a do-block ends with `return`")
					}
				})
			})
			e.self = outer
			return e.block(whole, func() { e.line("%s", body) }), whole

		case t.Name == "ListMonad":
			outer := e.self
			e.self = nil
			outVar := e.temp() + "__out"
			var emitList func(i int)
			emitList = func(i int) {
				if i == len(statements) {
					e.fail(block, "a do-block ends with `return`")
					return
				}
				s := statements[i]
				y := yielded(s)
				if loose(s, y) {
					e.fail(s, "write the step on its own first: `const x = yield* %s(...)`", bind.kids[0].text)
					return
				}
				switch {
				case s.kind == kReturn && y != nil:
					value, _ := step(y)
					e.line("%s = append(%s, (%s).Items...)", outVar, outVar, value)
				case s.kind == kReturn:
					value, _ := e.value(s.kids[0], inner)
					e.line("%s = append(%s, %s)", outVar, outVar, value)
				case y == nil && s.kind == kVarStmt:
					e.local(s)
					emitList(i + 1)
				case y == nil:
					e.fail(s, "a do-block holds `const`, `yield*` and `return`")
				default:
					value, held := step(y)
					elem := e.temp()
					e.line("for _, %s := range (%s).Items {", elem, value)
					e.scope(func() {
						bindVar(s, elem, held)
						emitList(i + 1)
					})
					e.line("}")
				}
			}
			body := e.capture(func() {
				e.scope(func() {
					e.line("var %s []%s", outVar, inner)
					emitList(0)
					e.line("return rt.List[%s]{Items: %s}", inner, outVar)
				})
			})
			e.self = outer
			return e.block(whole, func() { e.line("%s", body) }), whole

		case own && e.stateKinds[kind] != nil:
			spec := e.stateKinds[kind]
			pairInst := substitute(spec.pairType, []string{"A"}, []*Type{inner})
			stateVar := e.temp() + "__st"
			outer := e.self
			e.self = nil
			body := e.capture(func() {
				e.scope(func() {
					for i, s := range statements {
						y := yielded(s)
						if loose(s, y) {
							e.fail(s, "write the step on its own first: `const x = yield* %s(...)`", bind.kids[0].text)
							return
						}
						switch {
						case s.kind == kReturn && y != nil:
							value, _ := step(y)
							e.line("return (%s).%s(%s)", value, spec.runGo, stateVar)
							return
						case s.kind == kReturn:
							value, _ := e.value(s.kids[0], inner)
							e.line("return %s{%s: %s, %s: %s}", pairInst, spec.valGo, value, spec.nextGo, stateVar)
							return
						case y == nil && s.kind == kVarStmt:
							e.local(s)
						case y == nil:
							e.fail(s, "a do-block holds `const`, `yield*` and `return`")
							return
						default:
							value, held := step(y)
							res := e.temp()
							e.line("%s := (%s).%s(%s)", res, value, spec.runGo, stateVar)
							e.line("%s = %s.%s", stateVar, res, spec.nextGo)
							bindVar(s, res+"."+spec.valGo, held)
						}
						if i == len(statements)-1 {
							e.fail(block, "a do-block ends with `return`")
						}
					}
					if len(statements) == 0 {
						e.fail(block, "a do-block ends with `return`")
					}
				})
			})
			e.self = outer
			return fmt.Sprintf("%s{%s: func(%s %s) %s {\n%s}}", whole, spec.runGo, stateVar, spec.stateType, pairInst, body), whole
		}
	}
	var from func(i int) string
	from = func(i int) string {
		return e.capture(func() {
			if i == len(statements) {
				e.fail(block, "a do-block ends with `return`")
				return
			}
			s := statements[i]
			y := yielded(s)
			if loose(s, y) {
				e.fail(s, "write the step on its own first: `const x = yield* %s(...)`", bind.kids[0].text)
				return
			}
			switch {
			case s.kind == kReturn && y != nil: // binding and then `pure` is the value itself
				value, _ := step(y)
				e.line("return %s", value)
			case s.kind == kReturn:
				value, _ := e.value(s.kids[0], inner)
				e.line("return %s", pure(value))
			case y == nil && s.kind == kVarStmt:
				e.local(s)
				e.line("%s", from(i+1))
			case y == nil:
				e.fail(s, "a do-block holds `const`, `yield*` and `return`")
			default:
				value, held := step(y)
				given := e.temp()
				var rest string
				e.scope(func() {
					names := e.capture(func() {
						if s.kind != kVarStmt {
							return
						}
						d := s.child(kVarDeclList).child(kVarDecl)
						if pattern := d.kids[0]; patterned(pattern) {
							e.bind(pattern, given, held)
						} else {
							e.line("%s := %s\n_ = %s", ident(pattern.text), given, ident(pattern.text))
							e.env[pattern.text] = held
						}
					})
					rest = names + from(i+1)
				})
				e.line("return %s", andThen(value, fmt.Sprintf("func(%s %s) %s {\n%s}", given, held, whole, rest)))
			}
		})
	}
	return e.block(whole, func() { e.line("%s", from(0)) }), whole
}

// loose reports a `yield*` in a statement other than the one it is the whole value of.
func loose(s, step *node) (found bool) {
	var visit func(n *node)
	visit = func(n *node) {
		if n.kind == kFunctionExpr {
			return // a `Do` of its own
		}
		if n.kind == kYield && (step == nil || n.kids[len(n.kids)-1] != step) {
			found = true
		}
		for _, k := range n.kids {
			visit(k)
		}
	}
	visit(s)
	return found
}
