// The order `derive` promises, written out from the type: field by field, in the order
// declared, without looking anything up at run time.
package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// comparer gives a Go expression of type func(T, T) int for t, writing a function for a
// record the first time. It declines what it does not know how to write.
func (e *emitter) comparer(t *Type, building map[string]bool) (string, bool) {
	switch t.K {
	case tInt, tFloat, tString:
		return "rt.CompareOrdered[" + t.String() + "]", true
	case tBool:
		return "rt.CompareBool", true
	case tList:
		if each, ok := e.comparer(t.elem(), building); ok {
			if len(e.tparam) > 0 {
				return "rt.CompareList(" + each + ")", true
			}
			// a function of its own: a variable here would be part of what it is made from
			of := t.String()
			return e.declare("compare "+of+" "+each, func(name string) string {
				return fmt.Sprintf("func %s(a, b %s) int { return rt.CompareLists(a, b, %s) }", name, of, each)
			}), true
		}
	case tAny: // one of several kinds: by kind, then by value
		return "rt.CompareData[any]", true
	case tOption, tResult:
		if !e.isData(t, map[string]bool{}) {
			return "", false
		}
		return "rt.CompareData[" + t.String() + "]", true
	case tUnion:
		return e.unionComparer(t, building)
	case tVariant: // C16.6: concrete union variant narrowed by match
		if !e.isData(t, map[string]bool{}) {
			return "", false
		}
		return "rt.CompareData[" + t.String() + "]", true
	case tRecord:
		if rec := e.recordByName(t.Name); rec != nil && e.reg.boxed[rec.name] { // holds itself
			if !e.isData(t, map[string]bool{}) {
				return "", false
			}
			return "rt.CompareData[" + t.String() + "]", true
		}
		record := e.recordByName(t.Name)
		if record == nil || len(e.tparam) > 0 && len(t.Args) > 0 {
			return "", false
		}
		name := "compare__" + goWord(t.String())
		if done, ok := e.comparers[name]; ok {
			return name, done
		}
		if building[t.String()] {
			return name, true
		}
		building[t.String()] = true
		defer delete(building, t.String())
		// C16.7: buffer e.decls so a mid-way failure never leaves dangling helper decls/once vars.
		savedDecls := e.decls.String()
		var steps []string
		for _, f := range record.fields {
			each, ok := e.comparer(substitute(f.typ, record.params, t.Args), building)
			if !ok {
				e.decls.Reset()
				e.decls.WriteString(savedDecls)
				e.comparers[name] = false
				return "", false
			}
			steps = append(steps, fmt.Sprintf("if c := %s(a.%s, b.%s); c != 0 {\nreturn c\n}\n", each, exported(f.ts), exported(f.ts)))
		}
		e.comparers[name] = true
		fmt.Fprintf(&e.decls, "func %s(a, b %s) int {\n%sreturn 0\n}\n\n", name, t, strings.Join(steps, ""))
		return name, true
	}
	return "", false
}

// isData reports a type with no function, secret or handle anywhere in it, so that its values
// may be compared, ordered and shown. A part held as `any` is judged by the runtime.
func (e *emitter) isData(t *Type, seen map[string]bool) bool {
	if t == nil {
		return true
	}
	part := func(x *Type) bool { return e.isData(x, seen) }
	switch t.K {
	case tBool, tFloat, tString, tInt, tUnit, tAny, tUnknown, tNever, tParam:
		return true
	case tOpaque:
		return t.Name == "Bytes"
	case tOption, tList, tDict:
		return !slices.ContainsFunc(t.Args, func(x *Type) bool { return !part(x) })
	case tResult:
		return part(t.elem()) && (t.Fails == nil || part(t.Fails))
	case tRecord:
		if rec := e.recordByName(t.Name); rec != nil && !seen[t.String()] {
			seen[t.String()] = true
			// C16.6: substitute generic type arguments so `Box<Secret<string>>` or `Box<Fn>` is rejected!
			return !slices.ContainsFunc(rec.fields, func(f field) bool {
				return !e.isData(substitute(f.typ, rec.params, t.Args), seen)
			})
		}
		return true
	case tUnion:
		if u := e.unionByName(t.Name); u != nil && !seen[t.String()] {
			seen[t.String()] = true
			return !slices.ContainsFunc(u.variants, func(v *variant) bool {
				return slices.ContainsFunc(v.fields, func(f field) bool {
					return !e.isData(substitute(f.typ, u.params, t.Args), seen)
				})
			})
		}
		return true
	case tVariant: // C16.6: support concrete union variants in isData
		if u, v := e.variantByGoName(t.Name); v != nil && !seen[t.String()] {
			seen[t.String()] = true
			return !slices.ContainsFunc(v.fields, func(f field) bool {
				return !e.isData(substitute(f.typ, u.params, t.Args), seen)
			})
		}
		return true
	}
	return false
}

// variantByGoName finds the union and variant matching a concrete Go variant struct name.
func (e *emitter) variantByGoName(goName string) (*union, *variant) {
	for _, u := range e.reg.unions {
		for _, v := range u.variants {
			if v.goName == goName {
				return u, v
			}
		}
	}
	return nil, nil
}

// holdsItself reports a record or union some value of which contains another of its own type.
func (e *emitter) holdsItself(t *Type) bool {
	seen := map[string]bool{}
	var inside func(x *Type) bool
	inside = func(x *Type) bool {
		if x == nil {
			return false
		}
		if (x.K == tRecord || x.K == tUnion) && x.Name == t.Name {
			return true
		}
		if x.K == tRecord && !seen[x.Name] {
			seen[x.Name] = true
			if rec := e.recordByName(x.Name); rec != nil && slices.ContainsFunc(rec.fields, func(f field) bool { return inside(f.typ) }) {
				return true
			}
		}
		if x.K == tUnion && !seen[x.Name] {
			seen[x.Name] = true
			if u := e.unionByName(x.Name); u != nil && slices.ContainsFunc(u.variants, func(v *variant) bool {
				return slices.ContainsFunc(v.fields, func(f field) bool { return inside(f.typ) })
			}) {
				return true
			}
		}
		return slices.ContainsFunc(x.Args, inside)
	}
	if t.K == tRecord {
		rec := e.recordByName(t.Name)
		return rec != nil && slices.ContainsFunc(rec.fields, func(f field) bool { return inside(f.typ) })
	}
	u := e.unionByName(t.Name)
	return u != nil && !u.builtin && slices.ContainsFunc(u.variants, func(v *variant) bool {
		return slices.ContainsFunc(v.fields, func(f field) bool { return inside(f.typ) })
	})
}

// naturalOrder is the order of the data itself.
func (e *emitter) naturalOrder(n *node, t *Type) (string, bool) {
	e.needData(t, "orders")
	switch {
	case t.K == tInt && t.Name == "Int":
		return "rt.IntOrd", true
	case t.K == tString:
		return "rt.TextOrd", true
	}
	compare, ok := e.comparer(t, map[string]bool{})
	if !ok {
		said := strings.ReplaceAll(t.String(), "rt.", "") // as the program would say it
		if t.K == tFunc {
			said = "function"
		}
		e.fail(n, "a `%s` has no order of its own; give one, as in `dict(order)`", said)
		return "", false
	}
	return e.once("rt.DeriveBy[" + t.String() + "](" + compare + ").Ord()"), true
}

// shower gives a Go function writing a value of this type as the language would, or false
// where it is not data all the way down, or holds a secret. Named types get one function,
// which may call itself.
func (e *emitter) shower(t *Type) (string, bool) {
	if t == nil {
		return "rt.Quote", true // already refused: the error says why
	}
	switch t.K {
	case tString:
		return "rt.Quote", true
	case tInt:
		return t.String() + ".Show", true
	case tFloat:
		return "rt.ShowFloat", true
	case tOpaque:
		return "rt.Shown[rt.Bytes]", t.Name == "Bytes"
	case tAny: // a value of one of several kinds: the runtime sees which
		return "rt.Shown[any]", true
	case tBool, tUnit:
		return "rt.TextOf[" + t.String() + "]", true
	case tList, tOption:
		each, ok := e.shower(t.elem())
		if t.K == tList {
			return "rt.ShowList(" + each + ")", ok
		}
		return "rt.ShowOption(" + each + ")", ok
	case tResult:
		each, ok := e.shower(t.elem())
		ok = ok && (t.Fails == nil || e.isData(t.Fails, map[string]bool{})) // the error side too
		return "rt.ShowResult(" + each + ")", ok
	case tDict:
		key, one := e.shower(t.Args[0])
		value, two := e.shower(t.Args[1])
		return "rt.ShowDict(" + key + ", " + value + ")", one && two
	case tVariant: // C16.6: narrowed union variant can be shown directly
		return "rt.Shown[" + t.String() + "]", e.isData(t, map[string]bool{})
	case tRecord, tUnion:
		// one that holds itself is written into one growing buffer, by its shape: a function
		// building a string at each level would copy a deep value again and again
		if hasParam(t) {
			return "rt.Shown[" + t.String() + "]", true
		}
		if e.holdsItself(t) {
			return "rt.Shown[" + t.String() + "]", e.isData(t, map[string]bool{})
		}
		name := "show__" + goWord(t.String())
		if done, ok := e.showers[name]; ok {
			return name, done
		}
		e.showers[name] = true // while it is being written, a type may hold itself
		ok := true
		disc := "tag"
		if u := e.unionByName(t.Name); u != nil && t.K == tUnion {
			disc = u.disc()
		}
		object := func(of string, tag string, fields []field, params []string) string {
			var parts []string
			if tag != "" {
				shown := strconv.Quote(tag)
				if u := e.unionByName(t.Name); u != nil && u.told != "" {
					shown = tag
				}
				parts = append(parts, strconv.Quote(disc+": "+shown))
			}
			for _, f := range fields {
				each, fine := e.shower(substitute(f.typ, params, t.Args))
				ok = ok && fine
				parts = append(parts, strconv.Quote(f.ts+": ")+" + "+each+"("+of+"."+exported(f.ts)+")")
			}
			if len(parts) == 0 {
				return `"{}"`
			}
			if len(fields) > 0 && fields[0].ts == "0" { // a tuple, written as one
				var items []string
				for _, f := range fields {
					each, _ := e.shower(substitute(f.typ, params, t.Args))
					items = append(items, each+"("+of+"."+exported(f.ts)+")")
				}
				return `"[" + ` + strings.Join(items, ` + ", " + `) + ` + "]"`
			}
			return `"{ " + ` + strings.Join(parts, ` + ", " + `) + ` + " }"`
		}
		var body string
		if t.K == tRecord {
			record := e.recordByName(t.Name)
			if record == nil { // a record of the library's
				e.showers[name] = true
				fmt.Fprintf(&e.decls, "func %s(v %s) string {\nreturn rt.Shown(v)\n}\n\n", name, t)
				return name, true
			}
			body = "return " + object("v", "", record.fields, record.params) + "\n"
		} else {
			u := e.unionByName(t.Name)
			if u != nil && u.builtin { // the library's own unions
				e.showers[name] = true
				fmt.Fprintf(&e.decls, "func %s(v %s) string {\nreturn rt.Shown(v)\n}\n\n", name, t)
				return name, true
			}
			if u == nil {
				return "", false
			}
			if u.nilLeaf {
				body = fmt.Sprintf("if v == nil {\nreturn %s\n}\nreturn %s\n",
					object("v", u.emptyVar.tag, nil, nil),
					object("v", u.payloadVar.tag, u.payloadVar.fields, nil))
			} else {
				var cases strings.Builder
				for _, variant := range u.variants {
					goType := (&Type{K: tVariant, Name: variant.goName, Args: t.Args}).String()
					fmt.Fprintf(&cases, "case %s:\n_ = x\nreturn %s\n", goType, object("x", variant.tag, variant.fields, u.params))
				}
				body = "switch x := v.(type) {\n" + cases.String() + "}\nreturn \"\"\n"
			}
		}
		e.showers[name] = ok
		fmt.Fprintf(&e.decls, "func %s(v %s) string {\n%s}\n\n", name, t, body)
		return name, ok
	case tParam: // whatever it turns out to be, it is written as it is, a secret masked
		return "rt.Shown[" + t.String() + "]", true
	}
	return "", false
}

// same is `===` between data: Go's own where the value is flat, and otherwise the comparison
// written for the shape.
func (e *emitter) same(one, other string, t *Type) string {
	if t.K == tOpaque && t.Name == "Bytes" {
		return one + ".Equals(" + other + ")"
	}
	if t.K == tAny { // one of several kinds: each side says which as it goes in
		return "rt.Alike[any](" + one + ", " + other + ")"
	}
	if e.flat(t, map[string]bool{}) {
		return "(" + one + " == " + other + ")"
	}
	if compare, ok := e.comparer(t, map[string]bool{}); ok {
		return "(" + compare + "(" + one + ", " + other + ") == 0)"
	}
	return "rt.Alike(" + one + ", " + other + ")"
}

// flat reports a value that holds everything in itself.
func (e *emitter) flat(t *Type, seen map[string]bool) bool {
	switch t.K {
	case tInt, tFloat, tString, tBool:
		return true
	case tRecord:
		record := e.recordByName(t.Name)
		if record == nil || len(t.Args) > 0 || seen[t.Name] || e.reg.boxed[t.Name] {
			return false
		}
		seen[t.Name] = true
		defer delete(seen, t.Name)
		for _, f := range record.fields {
			if f.typ.K == tFloat || !e.flat(f.typ, seen) { // `NaN` must be equal to itself
				return false
			}
		}
		return true
	}
	return false
}

// unionComparer orders by variant first, as declared, and then by the variant's fields. A
// union may hold itself, so the function may be asked for while it is being written.
func (e *emitter) unionComparer(t *Type, building map[string]bool) (string, bool) {
	u := e.unionByName(t.Name) // C16.7: use unionByName rather than bare e.reg.unions[t.Name]
	if u == nil || u.builtin || len(u.params) > 0 || len(t.Args) > 0 {
		return "", false
	}
	name := "compare__" + goWord(t.Name)
	if done, ok := e.comparers[name]; ok {
		return name, done
	}
	if building[t.Name] {
		return name, true
	}
	building[t.Name] = true
	defer delete(building, t.Name)
	savedDecls := e.decls.String()
	if u.nilLeaf {
		var steps []string
		for _, f := range u.payloadVar.fields {
			each, ok := e.comparer(f.typ, building)
			if !ok {
				e.decls.Reset()
				e.decls.WriteString(savedDecls)
				e.comparers[name] = false
				return "", false
			}
			steps = append(steps, fmt.Sprintf("if c := %s(a.%s, b.%s); c != 0 {\nreturn c\n}\n", each, exported(f.ts), exported(f.ts)))
		}
		e.comparers[name] = true
		fmt.Fprintf(&e.decls, "func %s(a, b %s) int {\nif a == nil {\nif b == nil {\nreturn 0\n}\nreturn %d\n}\nif b == nil {\nreturn %d\n}\n%sreturn 0\n}\n\n",
			name, t, u.emptyRank-u.payloadRank, u.payloadRank-u.emptyRank, strings.Join(steps, ""))
		return name, true
	}
	var ranks, cases strings.Builder
	uses := false // whether any case reads the values it matched
	for rank, v := range u.variants {
		fmt.Fprintf(&ranks, "case %s:\nreturn %d\n", v.goName, rank)
		var steps []string
		for _, f := range v.fields {
			each, ok := e.comparer(f.typ, building)
			if !ok {
				e.decls.Reset()
				e.decls.WriteString(savedDecls)
				e.comparers[name] = false
				return "", false
			}
			steps = append(steps, fmt.Sprintf("if c := %s(x.%s, y.%s); c != 0 {\nreturn c\n}\n", each, exported(f.ts), exported(f.ts)))
		}
		// one switch finds the first's case and one assertion the second's: the ranks are asked
		// for only where the two differ
		other := fmt.Sprintf("return %d - rank__%s(b)\n", rank, goWord(t.Name))
		if len(steps) > 0 {
			uses = true
			fmt.Fprintf(&cases, "case %s:\ny, ok := b.(%s)\nif !ok {\n%s}\n%s", v.goName, v.goName, other, strings.Join(steps, ""))
		} else {
			fmt.Fprintf(&cases, "case %s:\nif _, ok := b.(%s); !ok {\n%s}\n", v.goName, v.goName, other)
		}
	}
	e.comparers[name] = true
	fmt.Fprintf(&e.decls, "func rank__%s(v %s) int {\nswitch v.(type) {\n%s}\nreturn -1\n}\n\n", goWord(t.Name), t, ranks.String())
	bind := "switch x := a.(type) {\n"
	if !uses {
		bind = "switch a.(type) {\n"
	}
	fmt.Fprintf(&e.decls, "func %s(a, b %s) int {\n%s%s}\nreturn 0\n}\n\n", name, t, bind, cases.String())
	return name, true
}
