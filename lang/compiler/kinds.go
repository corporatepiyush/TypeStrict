// Functions Go's generics cannot say: over a Kind, which Go has no form of, and over a type
// with a bound (`R extends { name: string }`, row polymorphism), whose fields a Go type
// parameter would not let the body read. Each is compiled once for every type it is used with.
package main

import (
	"regexp"
	"slices"
	"strings"
)

// kindFunction is a generic over kinds (units, tags), which Go cannot express, so each use gets its own copy.
type kindFunction struct {
	fn    *node
	kinds []string // the type parameters fixed at each use
}

// specialisation is one copy of such a function, with its types fixed.
type specialisation struct {
	name, of string
	bound    map[string]*Type
}

// kindParams lists a function's type parameters that stand for a Kind or have a bound. One
// bounded by `Effect` is in no value's type, so it needs no copy of the function.
func (e *emitter) kindParams(fn *node) (out []string) {
	for _, k := range fn.kids {
		if k.kind == kTypeParam && len(k.kids) > 1 && e.sourceOf(k.kids[1]) != "Effect" && !e.onlySizes(fn, k) {
			out = append(out, k.kids[0].text)
		}
	}
	return out
}

// onlySizes reports a number parameter that is nothing but a length or a side, as in
// `Vec<Option<Int>, N>` or `Fin<N>`: no value has that type, so the function needs no copy for it (`C16.14`).
func (e *emitter) onlySizes(fn, param *node) bool {
	if e.sourceOf(param.kids[1]) != "number" {
		return false
	}
	name := regexp.MustCompile(`\b` + regexp.QuoteMeta(param.kids[0].text) + `\b`)
	for _, p := range fn.kids {
		if p.kind == kParameter && len(p.kids) > 1 && name.MatchString(stripSizedTypes(e.sourceOf(p.kids[len(p.kids)-1]))) {
			return false
		}
	}
	return true
}

// stripSizedTypes removes balanced `Vec<...>`, `Grid<...>`, and `Fin<...>` substrings
// (handling nested angle brackets like `Vec<Option<Int>, N>` cleanly, `C16.14`).
func stripSizedTypes(s string) string {
	var out strings.Builder
	prefixes := []string{"Vec<", "Grid<", "Fin<"}
	for i := 0; i < len(s); {
		matched := ""
		for _, pref := range prefixes {
			if strings.HasPrefix(s[i:], pref) && (i == 0 || !isIdentChar(s[i-1])) {
				matched = pref
				break
			}
		}
		if matched == "" {
			out.WriteByte(s[i])
			i++
			continue
		}
		i += len(matched)
		depth := 1
		for i < len(s) && depth > 0 {
			switch s[i] {
			case '<':
				depth++
			case '>':
				if i > 0 && s[i-1] == '=' {
					i++
					continue
				}
				depth--
			}
			i++
		}
	}
	return out.String()
}

func isIdentChar(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_' || b == '$'
}

// specialise compiles a call to a kind-generic function, writing the copy it needs once.
func (e *emitter) specialise(n *node, name string, args []*node, want *Type) (string, *Type) {
	generic := e.kindFns[name]
	explicit := typeArgs(n)
	all := parts(generic.fn).typeParams
	bound := map[string]*Type{}
	var words []string
	var inferred map[string]*Type
	for _, p := range generic.kinds {
		i := slices.Index(all, p)
		var k *Type
		kind := e.isKind(generic.fn, p)
		switch {
		case i < len(explicit):
			k = e.annotation(explicit[i])
		case kind:
			// C16.14: match each kind parameter `p` to the argument whose declared parameter
			// mentions `p` (so 2-kind generics `<F extends Kind, G extends Kind>(mf, mg)` do
			// NOT bind both `F` and `G` to `args[0]`!).
			fnParams := parts(generic.fn).params
			pat := regexp.MustCompile(`\b` + regexp.QuoteMeta(p) + `\b`)
			for ai, a := range args {
				if ai < len(fnParams) && len(fnParams[ai].kids) > 1 && !pat.MatchString(e.sourceOf(fnParams[ai].kids[len(fnParams[ai].kids)-1])) {
					continue
				}
				if found := e.kindNamed().FindString(e.typeString(e.typeOf(a).ID)); found != "" && k == nil {
					k = e.resolve(found)
				}
				if k == nil && a.kind == kIdentifier {
					k = e.dictionaryKind(e.env[a.text])
				}
			}
			// Fallback to any dictionary argument when parameter annotations don't directly name `p`.
			for _, a := range args {
				if k != nil {
					break
				}
				if found := e.kindNamed().FindString(e.typeString(e.typeOf(a).ID)); found != "" {
					k = e.resolve(found)
				}
			}
			for _, a := range args {
				if k == nil && a.kind == kIdentifier {
					k = e.dictionaryKind(e.env[a.text])
				}
			}
			if k == nil {
				return e.fail(n, "name the kind: `%s<OptionKind>(...)`", name)
			}
		default: // read the type off the arguments
			if inferred == nil {
				inferred = e.boundBy(generic.fn, args)
			}
			k = inferred[p]
		}
		switch {
		case kind && k.K != tKind:
			return e.fail(explicit[i], "`%s` is not a kind", e.sourceOf(explicit[i]))
		case k == nil || !k.known() || vague(k):
			return e.fail(n, "cannot work out the type `%s` of this call; give it as a type argument", p)
		}
		bound[p] = k
		if kind {
			var word strings.Builder
			word.WriteString(k.Name)
			for _, a := range k.Args { // two `ConstKind`s differ in what they hold
				word.WriteString(goWord(a.String()))
			}
			words = append(words, word.String())
		} else {
			words = append(words, goWord(k.String()))
		}
	}
	special := e.copyFor(name, words, bound)
	sig := e.globals[special]
	if len(e.typeParams[sig]) > 0 {
		if len(explicit) > 0 {
			return e.fail(n, "leave the type arguments to be worked out: this function has bounded and open ones")
		}
		return e.genericCall(n, special, sig, args, want, true)
	}
	return special + "(" + strings.TrimSuffix("ctx__, "+e.args(args, sig.Args...), ", ") + ")", sig.Ret
}

// copyFor names the copy of a bounded function for these types, writing it the first time.
func (e *emitter) copyFor(name string, words []string, bound map[string]*Type) string {
	generic := e.kindFns[name]
	special := name + "__" + strings.Join(words, "_")
	if _, done := e.env[special]; !done {
		saved := e.kindBound
		e.kindBound = bound
		e.env[special] = e.signature(generic.fn)
		e.globals[special] = e.env[special]
		e.tops[special] = e.env[special]
		e.kindBound = saved
		e.queue = append(e.queue, specialisation{special, name, bound})
	}
	return special
}

// specialValue is a bounded function handed on as a value: the copy for what it will be given.
func (e *emitter) specialValue(n *node, want *Type) (string, *Type) {
	generic := e.kindFns[n.text]
	a := parts(generic.fn)
	saved, kinds := e.tparam, e.kindBound
	e.kindBound = nil
	e.tparam = e.parameters(a.typeParams)
	var declared []*Type
	for _, p := range a.params {
		declared = append(declared, e.annotation(p.kids[len(p.kids)-1]))
	}
	e.tparam, e.kindBound = saved, kinds
	inferred := map[string]*Type{}
	for i, d := range declared {
		if i < len(want.Args) {
			e.unify(d, want.Args[i], inferred)
		}
	}
	bound := map[string]*Type{}
	var words []string
	for _, p := range generic.kinds {
		k := inferred[p]
		if k == nil || !k.known() || vague(k) || e.isKind(generic.fn, p) {
			return e.fail(n, "cannot tell which `%s` this is for; write `(x) => %s(x)`", n.text, n.text)
		}
		bound[p] = k
		words = append(words, goWord(k.String()))
	}
	special := e.copyFor(n.text, words, bound)
	sig := e.globals[special]
	if len(e.typeParams[sig]) > 0 {
		return e.fail(n, "`%s` has open type parameters too; write `(x) => %s(x)`", n.text, n.text)
	}
	return e.closure(special, sig), sig
}

// isKind reports a type parameter that ranges over kinds rather than ordinary types.
func (e *emitter) isKind(fn *node, param string) bool {
	return slices.ContainsFunc(fn.kids, func(k *node) bool {
		return k.kind == kTypeParam && k.kids[0].text == param && len(k.kids) > 1 && e.sourceOf(k.kids[1]) == "Kind"
	})
}

// boundBy unifies a generic function's declared parameters with the arguments of one call.
func (e *emitter) boundBy(fn *node, args []*node) map[string]*Type {
	a := parts(fn)
	saved, kinds := e.tparam, e.kindBound
	e.kindBound = nil
	e.tparam = e.parameters(a.typeParams)
	var declared []*Type
	for _, p := range a.params {
		declared = append(declared, e.annotation(p.kids[len(p.kids)-1]))
	}
	e.tparam, e.kindBound = saved, kinds
	bound := map[string]*Type{}
	for i, arg := range args {
		if i < len(declared) && arg.kind != kArrowFn {
			e.unify(declared[i], e.checked(arg), bound)
		}
	}
	return bound
}
