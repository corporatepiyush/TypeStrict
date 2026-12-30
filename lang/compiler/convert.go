// Shapes. The checker lets a wider record or a narrower union stand where a smaller or
// larger one is expected. Go's structs do not, so the value is converted where it crosses.
package main

import (
	"fmt"
	"slices"
	"strings"
)

// shape returns the fields of a record or of one case of a union.
func (e *emitter) shape(t *Type) ([]field, []string, bool) {
	if t.K == tRecord {
		if rec := e.recordByName(t.Name); rec != nil {
			return rec.fields, rec.params, true
		}
	}
	if t.K == tVariant {
		for _, u := range e.reg.unions {
			for _, v := range u.variants {
				if v.goName == t.Name {
					return v.fields, u.params, true
				}
			}
		}
	}
	return nil, nil, false
}

// unionByName finds the sum type behind a generated Go name.
func (e *emitter) unionByName(goName string) *union {
	for _, u := range e.reg.unions {
		if u.name == goName {
			return u
		}
	}
	return nil
}

// converter returns a Go function from got to want, writing it the first time it is needed.
func (e *emitter) converter(got, want *Type) (string, bool) {
	key := got.String() + " -> " + want.String()
	if name, ok := e.converters[key]; ok {
		return name, name != ""
	}
	name := fmt.Sprintf("convert%d__c", len(e.converters)+1)
	e.converters[key] = name // recursive types convert through themselves
	body, ok := e.conversion(got, want)
	if !ok {
		e.converters[key] = ""
		return "", false
	}
	fmt.Fprintf(&e.decls, "func %s(x %s) %s {\n%s}\n\n", name, got, want, body)
	return name, true
}

// fields builds a struct of type to, with shape `want`, from the value x of shape `got`.
func (e *emitter) fields(x, to string, got, want []field) (string, bool) {
	var out []string
	for _, w := range want {
		i := slices.IndexFunc(got, func(g field) bool { return g.ts == w.ts })
		if i < 0 {
			return "", false
		}
		value, ok := e.converted(x+"."+exported(w.ts), got[i].typ, w.typ)
		if !ok {
			return "", false
		}
		out = append(out, exported(w.ts)+": "+value)
	}
	return to + "{" + strings.Join(out, ", ") + "}", true
}

// converted rewraps a value whose Go type differs from what is wanted, as between a variant and its union.
func (e *emitter) converted(x string, got, want *Type) (string, bool) {
	if same(got, want) {
		return x, true
	}
	fn, ok := e.converter(got, want)
	if !ok {
		return "", false
	}
	return fn + "(" + x + ")", true
}

// conversion writes the body of the Go function that performs one such rewrap.
func (e *emitter) conversion(got, want *Type) (string, bool) {
	switch {
	case want.K == tAny:
		return "return x\n", true
	case got.K == tAny && want.known() && !hasParam(want):
		return fmt.Sprintf("return x.(%s)\n", want), true
	case got.K == want.K && (got.K == tList || got.K == tOption || got.K == tResult || got.K == tIO):
		f, ok := e.converter(got.elem(), want.elem())
		if !ok {
			return "", false
		}
		if got.K == tList {
			return fmt.Sprintf("return x.Map[%s](%s)\n", want.elem(), f), true
		}
		return fmt.Sprintf("return x.Map(%s)\n", f), true
	case got.K == tFunc && want.K == tFunc && len(got.Args) == len(want.Args):
		var params, args []string
		for i := range want.Args {
			a, ok := e.converted(fmt.Sprintf("a%d", i), want.Args[i], got.Args[i])
			if !ok {
				return "", false
			}
			params = append(params, fmt.Sprintf("a%d %s", i, want.Args[i]))
			args = append(args, a)
		}
		result, ok := e.converted("x("+strings.Join(args, ", ")+")", got.Ret, want.Ret)
		if !ok {
			return "", false
		}
		return fmt.Sprintf("return func(%s) %s { return %s }\n", strings.Join(params, ", "), want.Ret, result), true
	case want.K == tRecord && (got.K == tRecord || got.K == tVariant):
		from, fromParams, ok1 := e.shape(got)
		to, toParams, ok2 := e.shape(want)
		if !ok1 || !ok2 {
			return "", false
		}
		// a use of a generic record has its fields with the arguments put in
		filled := func(fields []field, params []string, args []*Type) []field {
			out := make([]field, len(fields))
			for i, f := range fields {
				out[i] = field{f.ts, substitute(f.typ, params, args)}
			}
			return out
		}
		value, ok := e.fields("x", want.String(), filled(from, fromParams, got.Args), filled(to, toParams, want.Args))
		return "return " + value + "\n", ok
	case want.K == tUnion && (got.K == tUnion || got.K == tVariant):
		target := e.unionByName(want.Name)
		if target == nil || target.builtin || len(want.Args) > 0 || len(got.Args) > 0 {
			return "", false
		}
		arm := func(x string, v *variant) (string, bool) {
			i := slices.IndexFunc(target.variants, func(w *variant) bool { return w.tag == v.tag })
			if i < 0 {
				return "", false
			}
			tv := target.variants[i]
			if target.nilLeaf {
				if tv == target.emptyVar {
					return target.name + "(nil)", true
				}
				lit, ok := e.fields(x, tv.goName, v.fields, tv.fields)
				return "&" + lit, ok
			}
			return e.fields(x, tv.goName, v.fields, tv.fields)
		}
		if got.K == tVariant {
			for _, u := range e.reg.unions {
				for _, v := range u.variants {
					if v.goName == got.Name {
						value, ok := arm("x", v)
						return "return " + value + "\n", ok
					}
				}
			}
			return "", false
		}
		source := e.unionByName(got.Name)
		if source == nil || source.builtin {
			return "", false
		}
		if source.nilLeaf {
			emptyVal, ok1 := arm("x", source.emptyVar)
			nodeVal, ok2 := arm("x", source.payloadVar)
			if !ok1 || !ok2 {
				return "", false
			}
			return fmt.Sprintf("if x == nil {\nreturn %s\n}\nreturn %s\n", emptyVal, nodeVal), true
		}
		var b strings.Builder
		b.WriteString("switch v := x.(type) {\n")
		for _, v := range source.variants {
			value, ok := arm("v", v)
			if !ok {
				return "", false
			}
			fmt.Fprintf(&b, "case %s:\n_ = v\nreturn %s\n", v.goName, value)
		}
		b.WriteString("}\nrt.Unreachable()\npanic(0)\n")
		return b.String(), true
	}
	return "", false
}
