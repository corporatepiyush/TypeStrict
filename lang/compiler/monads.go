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
func (e *emitter) declareDictionary(d *node, kind string) {
	name := d.kids[0].text
	if other := e.monads[kind]; other != "" {
		e.fail(d, "`%s` already has its dictionary, `%s`: a kind has one, as a type has one instance", kind, other)
		return
	}
	e.monads[kind] = name
	e.env[name] = named(tRecord, dictionaryType(kind))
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
	switch kind, own := e.ownDictionary(t); {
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
