// Code written from a type or a literal: the schema of a type.
package main

import (
	"fmt"
	"slices"
	"strings"
)

// ---- schema<T>() ----

// derived returns an expression for the schema of t, declaring the schemas of named types.
// A type that contains itself refers to its own schema through rt.Later.
func (e *emitter) derived(t *Type) (string, bool) {
	if t.Mark != "" { // read as the plain type, then held to what the mark promises
		plain := *t
		plain.Mark = ""
		inner, ok := e.derived(&plain)
		rule := map[string]string{"nonzero": "v != 0", "natural": "v >= 0", "positive": "v > 0", "nonempty": "v.Len() > 0"}[t.Mark]
		return fmt.Sprintf("%s.Refine(rt.NewRefinement(func(v %s) bool { return %s }))", inner, &plain, rule), ok
	}
	if t.Checked != "" {
		plain := *t
		plain.Checked = ""
		inner, ok := e.derived(&plain)
		check, found := e.checkNamed(t.Checked, &plain)
		return inner + ".Refine(" + check + ")", ok && found
	}
	switch t.K {
	case tSecret:
		inner, ok := e.derived(t.elem())
		return "rt.SecretSchema(" + inner + ")", ok && t.elem().K == tString
	case tAny:
		return e.oneOf(t.Alts)
	case tString:
		if t.Enum != nil {
			return "rt.EnumSchema(" + strings.Join(t.Enum, ", ") + ")", true
		}
		return "rt.TextSchema", true
	case tDict:
		inner, ok := e.derived(t.Args[1])
		return "rt.DictSchema(" + inner + ")", ok && t.Args[0].K == tString && t.Args[0].Enum == nil
	case tBool:
		return "rt.BoolSchema", true
	case tFloat:
		return "rt.FloatSchema", true
	case tInt:
		if bounds, sized := sizes[t.Name]; sized {
			return fmt.Sprintf("rt.SizedSchema[rt.%s](%s)", t.Name, bounds), true
		}
		if t.Name != "Int" {
			return "", false // an unsigned 64-bit number does not fit the reader
		}
		if t.Range != "" {
			lo, hi, _ := strings.Cut(t.Range, "..")
			return "rt.RangeSchema(" + lo + ", " + hi + ")", true
		}
		return "rt.IntSchema", true
	case tList, tOption:
		inner, ok := e.derived(t.elem())
		if t.K == tList {
			return "rt.ListSchema(" + inner + ")", ok
		}
		return "rt.OptionalSchema(" + inner + ")", ok && t.elem().K != tOption
	case tRecord, tUnion:
		return e.namedSchema(t)
	}
	return "", false
}

// oneOf is the schema of a union of unlike values, such as `Int | string`: each member is told by
// the kind of JSON value it is written as, so no two may be written as the same kind.
func (e *emitter) oneOf(alts []*Type) (string, bool) {
	var members []*Type
	text := -1
	for _, a := range alts {
		if a.K != tString {
			members = append(members, a)
		} else if text < 0 {
			text, members = len(members), append(members, a)
		} else { // `"a" | Int | "b"`: one member of texts, listed only if every part was
			merged := &Type{K: tString}
			if members[text].Enum != nil && a.Enum != nil {
				merged.Enum = slices.Compact(slices.Sorted(slices.Values(append(slices.Clone(members[text].Enum), a.Enum...))))
			}
			members[text] = merged
		}
	}
	if len(members) == 1 {
		return e.derived(members[0])
	}
	seen := map[byte]bool{}
	var out []string
	for _, m := range members {
		kind := map[kind]byte{tInt: '0', tFloat: '0', tString: '"', tBool: 't', tList: '[', tRecord: '{', tDict: '{', tUnion: '{'}[m.K]
		if m.K == tRecord && e.recordByName(m.Name) != nil && len(e.recordByName(m.Name).fields) > 0 && e.recordByName(m.Name).fields[0].ts == "0" {
			kind = '[' // a tuple is a JSON array
		}
		inner, ok := e.derived(m)
		if kind == 0 || seen[kind] || !ok {
			return "", false
		}
		seen[kind] = true
		out = append(out, fmt.Sprintf("rt.Alt(%q, %s),\n", kind, inner))
	}
	return "rt.OneOfSchema(\n" + strings.Join(out, "") + ")", len(out) > 0
}

// checkNamed is the check of the `newtype` of a name. There is one of each name. The
// constant holding it is read when data is decoded, not when the schema is made.
func (e *emitter) checkNamed(name string, t *Type) (string, bool) {
	if name == "Port" {
		return "rt.Port", true
	}
	for _, s := range e.tree.root.kids {
		if s.kind != kVarStmt {
			continue
		}
		d := s.child(kVarDeclList).child(kVarDecl)
		value := d.kids[len(d.kids)-1]
		if value.kind == kCall && value.kids[0].kind == kIdentifier && value.kids[0].text == "newtype" {
			if args := callArgs(value); len(args) == 2 && args[0].text == name {
				return fmt.Sprintf("rt.NewRefinement(func(v %s) bool { return %s.Holds(v) })", t, ident(d.kids[0].text)), true
			}
		}
	}
	return "", false
}

// namedSchema reuses one decoder per type, which also lets recursive types refer to themselves.
func (e *emitter) namedSchema(t *Type) (string, bool) {
	key := t.String()      // the Go type
	cached := t.identity() // and what is checked: Box<Int> and Box<Between<1, 5>> are one Go type
	if s, ok := e.schemas[cached]; ok {
		if !s.done {
			return "rt.Later(&" + s.name + ")", true
		}
		return s.name, true
	}
	s := &derivedSchema{name: fmt.Sprintf("schema%d__d", len(e.schemas)+1)}
	e.schemas[cached] = s
	var body string
	ok := true
	object := func(constructor, goType string, fields []field, params []string) string {
		var members []string
		for _, f := range fields {
			ft := substitute(f.typ, params, t.Args)
			inner, fine := e.derived(ft)
			ok = ok && fine
			name := exported(f.ts)
			members = append(members, fmt.Sprintf("rt.Prop(%q, %s, func(r %s) %s { return r.%s }, func(r *%s, v %s) { r.%s = v }),\n",
				f.ts, inner, goType, ft, name, goType, ft, name))
		}
		return "rt." + constructor + "[" + goType + "](\n" + strings.Join(members, "") + ")"
	}
	if t.K == tRecord {
		rec := e.recordByName(t.Name)
		if rec == nil {
			return "", false
		}
		if e.reg.boxed[rec.name] { // read into the struct, and handed on as its address
			body = "rt.Boxed(" + object("ObjectSchema", strings.Replace(key, rec.name, rec.name+box, 1), rec.fields, rec.params) + ")"
		} else if len(rec.fields) > 0 && rec.fields[0].ts == "0" { // a tuple is a JSON array
			body = object("TupleSchema", key, rec.fields, rec.params)
		} else {
			body = object("ObjectSchema", key, rec.fields, rec.params)
		}
	} else {
		u := e.unionByName(t.Name)
		if u == nil {
			return "", false
		}
		var cases []string
		for _, v := range u.variants {
			if u.nilLeaf {
				if v == u.emptyVar {
					inner := object("TaggedSchema", "struct{}", nil, nil)
					cases = append(cases, fmt.Sprintf("rt.Case(%q, %s, func(struct{}) %s { return nil }, func(u %s) (struct{}, bool) { return struct{}{}, u == nil }),\n",
						v.tag, inner, key, key))
				} else {
					goType := v.goName
					inner := object("TaggedSchema", goType, v.fields, nil)
					cases = append(cases, fmt.Sprintf("rt.Case(%q, %s, func(v %s) %s { return &v }, func(u %s) (%s, bool) { if u == nil { return %s{}, false }; return *u, true }),\n",
						v.tag, inner, goType, key, key, goType, goType))
				}
				continue
			}
			goType := (&Type{K: tVariant, Name: v.goName, Args: t.Args}).String()
			inner := object("TaggedSchema", goType, v.fields, u.params)
			if u.by != "" {
				inner = strings.Replace(inner, "rt.TaggedSchema["+goType+"](\n", fmt.Sprintf("rt.TaggedBy[%s](%q,\n", goType, u.by), 1)
			}
			cases = append(cases, fmt.Sprintf("rt.Case(%q, %s, func(v %s) %s { return v }, func(u %s) (%s, bool) { v, ok := u.(%s); return v, ok }),\n",
				v.tag, inner, goType, key, key, goType, goType))
		}
		body = "rt.UnionSchema[" + key + "](\n" + strings.Join(cases, "") + ")"
		if u.by != "" {
			body = fmt.Sprintf("rt.UnionBy[%s](%q,\n%s)", key, u.by, strings.Join(cases, ""))
		}
		if u.told != "" { // the telling field is JSON's `true`, `false` or a number, not a string
			body = strings.Replace(body, "rt.UnionBy[", "rt.UnionByBare[", 1)
			body = strings.ReplaceAll(body, "rt.TaggedBy[", "rt.TaggedByBare[")
		}
	}
	s.done = true
	fmt.Fprintf(&e.decls, "var %s rt.Schema[%s]\n\n", s.name, key)
	fmt.Fprintf(&e.inits, "%s = %s\n", s.name, body) // after the schemas it is made of
	return s.name, ok
}

// sizes are the bounds of the integers narrower than Int.
var sizes = map[string]string{"I8": "-128, 127", "I16": "-32768, 32767", "I32": "-2147483648, 2147483647",
	"U8": "0, 255", "U16": "0, 65535", "U32": "0, 4294967295"}

// derivedSchema is a decoder being generated, `done` once it may be used directly.
type derivedSchema struct {
	name string
	done bool
}
