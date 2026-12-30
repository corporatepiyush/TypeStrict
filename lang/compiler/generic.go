// Calls of generic functions: the type arguments are read off the arguments, so that the
// Go call names them and the result has a definite type.
package main

import "strings"

// unify learns type arguments by matching a parameter's type against what was passed. Two
// records are matched field by field, so a literal can decide what a generic record holds.
func (e *emitter) unify(param, arg *Type, bound map[string]*Type) { e.unifyTo(param, arg, bound, 8) }

// unifyTo is unify, looking no deeper than a self-holding record needs.
func (e *emitter) unifyTo(param, arg *Type, bound map[string]*Type, depth int) {
	if param == nil || arg == nil || depth == 0 {
		return
	}
	if param.K == tParam {
		if _, ok := bound[param.Name]; !ok && arg.known() && (!vague(arg) || e.lastResort && hasAny(arg)) {
			bound[param.Name] = arg
		}
		return
	}
	if param.K == tRecord && arg.K == tRecord && param.Name != arg.Name {
		wanted, wantedParams, ok := e.shape(param)
		given, givenParams, found := e.shape(arg)
		if ok && found {
			for _, w := range wanted {
				for _, g := range given {
					if g.ts == w.ts {
						e.unifyTo(instantiate(w.typ, zip(wantedParams, param.Args)), instantiate(g.typ, zip(givenParams, arg.Args)), bound, depth-1)
					}
				}
			}
			return
		}
	}
	for i := range param.Args {
		if i < len(arg.Args) {
			e.unifyTo(param.Args[i], arg.Args[i], bound, depth-1)
		}
	}
	e.unifyTo(param.Ret, arg.Ret, bound, depth-1)
}

// zip pairs a declaration's type parameters with the arguments one use of it gives.
func zip(params []string, args []*Type) map[string]*Type {
	out := map[string]*Type{}
	for i, p := range params {
		if i < len(args) {
			out[p] = args[i]
		}
	}
	return out
}

// instantiate replaces type parameters with the learned arguments.
func instantiate(t *Type, bound map[string]*Type) *Type {
	if t == nil {
		return nil
	}
	if t.K == tParam {
		if b, ok := bound[t.Name]; ok {
			return b
		}
		return t
	}
	out := t.copied()
	out.Ret = instantiate(t.Ret, bound)
	for i, a := range out.Args {
		out.Args[i] = instantiate(a, bound)
	}
	return out
}

// genericCall compiles a call to a generic function, inferring its type arguments.
func (e *emitter) genericCall(n *node, fn string, t *Type, args []*node, want *Type, top bool) (string, *Type) {
	bound := map[string]*Type{}
	if explicit := typeArgs(n); len(explicit) > 0 {
		for i, a := range explicit {
			if i < len(e.order(t)) {
				bound[e.order(t)[i]] = e.annotation(a)
			}
		}
	}
	codes := make([]string, len(args))
	got := make([]*Type, len(args))
	// Plain arguments first: they decide the parameter types of the function arguments.
	for _, functions := range []bool{false, true} {
		for i, a := range args {
			if (a.kind == kArrowFn) != functions || i >= len(t.Args) {
				continue
			}
			w := instantiate(t.Args[i], bound)
			switch {
			case functions:
				codes[i], got[i] = e.lambda(a, w.Args, pick(w.Ret))
			case hasParam(w):
				codes[i], got[i] = e.expr(a, nil)
			default:
				codes[i], got[i] = e.expr(a, w)
			}
			e.unify(t.Args[i], got[i], bound)
		}
	}
	e.unify(t.Ret, want, bound)
	// a union of unlike values is held as `any`: taken only if no other argument says more
	e.lastResort = true
	for i := range codes {
		e.unify(t.Args[i], got[i], bound)
	}
	e.lastResort = false
	for i := range codes {
		if w := instantiate(t.Args[i], bound); !hasParam(w) {
			e.at = args[i]
			// a function written here whose result was still open is written again, now it is not
			if args[i].kind == kArrowFn && w.K == tFunc && got[i] != nil && got[i].Ret != nil && w.Ret != nil && got[i].Ret.String() != w.Ret.String() {
				codes[i], got[i] = e.lambda(args[i], w.Args, w.Ret)
			}
			codes[i] = e.coerce(codes[i], got[i], w)
		}
	}
	if callee := n.kids[0]; callee.kind == kIdentifier {
		e.gives(n, callee.text, e.order(t), bound)
	}
	var types []string
	// a parameter that stands for effects is in no Go type, so there is nothing to say for it
	for _, p := range written(e.order(t), t) {
		b, ok := bound[p]
		if !ok {
			return e.fail(n, "cannot work out the type `%s` of this call; give it as a type argument", p)
		}
		types = append(types, b.String())
	}
	if top {
		codes = append([]string{"ctx__"}, codes...)
	}
	if len(types) > 0 {
		fn += "[" + strings.Join(types, ", ") + "]"
	}
	code, result := fn+"("+strings.Join(codes, ", ")+")", instantiate(t.Ret, bound)
	// a result worked out from the arguments, held as `any`: here the checker knows what it is
	if hasAny(result) {
		if known := e.checked(n); known.known() && !hasAny(known) && !hasParam(known) {
			return e.coerce(code, result, known), known
		}
	}
	return code, result
}

// pick returns a result type only when nothing in it is still open.
func pick(t *Type) *Type {
	if hasParam(t) {
		return nil
	}
	return t
}

// order lists a generic signature's type parameters as declared.
func (e *emitter) order(sig *Type) []string { return e.typeParams[sig] }
