// Destructuring, template strings and record spread. Each is rewritten into field reads,
// concatenation and struct literals.
package main

import (
	"slices"
	"strconv"
	"strings"
)

// bind writes the names a pattern takes out of the value held in source.
func (e *emitter) bind(pattern *node, source string, t *Type) {
	for at, element := range pattern.kids {
		if element.kind != kBinding || len(element.kids) == 0 { // a gap: that part is not named
			continue
		}
		name := element.kids[len(element.kids)-1]
		key := element.kids[0].text
		if len(element.kids) == 1 {
			key = name.text
		}
		fields, params, ok := e.shape(t)
		if pattern.kind == kArrayBind { // a tuple's parts are its fields "0", "1", ...
			key = strconv.Itoa(at)
			if ok && (len(fields) == 0 || fields[0].ts != "0") {
				ok = false
			}
			if !ok {
				e.fail(element, "only a tuple is taken apart by position; use `view(list)` and `match` for a list")
				return
			}
		}
		i := slices.IndexFunc(fields, func(f field) bool { return f.ts == key })
		if !ok || i < 0 {
			e.fail(element, "no field `%s` to take out of %s", key, t)
			return
		}
		value, ft := source+"."+exported(key), substitute(fields[i].typ, params, t.Args)
		if patterned(name) {
			inner := e.temp()
			e.line("%s := %s", inner, value)
			e.bind(name, inner, ft)
			continue
		}
		e.env[name.text] = ft
		e.line("%s := %s\n_ = %s", ident(name.text), value, ident(name.text))
	}
}

// patterned reports a name that is really a pattern taking a value apart.
func patterned(n *node) bool { return n.kind == kObjectBind || n.kind == kArrayBind }

// parameter registers one parameter of a function, returning its Go name and the
// statements a destructuring pattern needs at the start of the body.
func (e *emitter) parameter(p *node, t *Type) (string, string) {
	pattern := p.kids[0]
	if !patterned(pattern) {
		e.env[pattern.text] = t
		return ident(pattern.text), ""
	}
	name := e.temp()
	return name, e.capture(func() { e.bind(pattern, name, t) })
}

// bindParam writes the declaration of a parameter whose value is already held in source,
// for functions that are written in place.
func (e *emitter) bindParam(p *node, value string, t *Type) string {
	name, statements := e.parameter(p, t)
	if name == "_" {
		return "_ = " + value + "\n"
	}
	return name + " := " + value + "\n_ = " + name + "\n" + statements
}

// piece is one part of a template: text written in the program, or a value to be written out.
type piece struct {
	code    string
	literal bool
	number  *Type // an integer, written without first becoming a string of its own
}

// template compiles a template string. Joining strings allocates once, but each number made
// into a string first allocates again, so a template with numbers is written into one buffer.
func (e *emitter) template(n *node) (string, *Type) {
	if n.kind == kPlainText {
		return strconv.Quote(n.text), simple(tString)
	}
	var pieces []piece
	add := func(literal string) {
		if literal != "" {
			pieces = append(pieces, piece{code: strconv.Quote(literal), literal: true})
		}
	}
	for _, k := range n.kids {
		switch k.kind {
		case kTemplateHead:
			add(k.text)
		case kTemplateSpan:
			value := k.kids[0]
			if receiver, _, args, ok := isCall(value, "show"); ok && len(args) == 0 && e.checked(receiver).K == tInt {
				value = receiver // `${n.show()}` says what `${n}` does
			}
			code, t := e.expr(value, nil)
			switch {
			case t.K == tInt:
				pieces = append(pieces, piece{code: code, number: t})
			case saysItself(t):
				pieces = append(pieces, piece{code: code + ".Show()"})
			case t.K != tString:
				pieces = append(pieces, piece{code: "rt.Text(" + code + ")"})
			default:
				pieces = append(pieces, piece{code: code})
			}
			add(k.kids[1].text)
		}
	}
	if len(pieces) == 0 {
		return `""`, simple(tString)
	}
	// One buffer, when there is a number among other parts and every other part is written in
	// the program: a string built up in a loop must stay a joining of strings, which the second
	// stage turns into a builder.
	buffered := len(pieces) > 1 && slices.ContainsFunc(pieces, func(p piece) bool { return p.number != nil }) &&
		!slices.ContainsFunc(pieces, func(p piece) bool { return p.number == nil && !p.literal })
	if buffered {
		out := "make([]byte, 0, 64)" // on the stack while what is written stays this short
		for _, p := range pieces {
			switch {
			case p.literal:
				out = "append(" + out + ", " + p.code + "...)"
			case strings.HasPrefix(p.number.Name, "U"):
				out = "rt.AppendUint(" + out + ", " + p.code + ")"
			default:
				out = "rt.AppendInt(" + out + ", " + p.code + ")"
			}
		}
		return "string(" + out + ")", simple(tString)
	}
	parts := make([]string, len(pieces))
	for i, p := range pieces {
		parts[i] = p.code
		if p.number != nil {
			parts[i] += ".Show()"
		}
	}
	return "(" + strings.Join(parts, " + ") + ")", simple(tString)
}

// saysItself reports a value with a `.show()` of its own.
func saysItself(t *Type) bool { return t.K == tInt || t.K == tOpaque && t.Name == "Duration" }

// spread builds `{ ...base, field: value }`: the fields written later win.
func (e *emitter) spread(n *node, want *Type) (string, *Type) {
	t := want
	if t == nil || t.K != tRecord {
		t = e.checked(n)
	}
	fields, params, ok := e.shape(t)
	if !ok {
		return e.fail(n, "a spread builds a record; give the result a named type")
	}
	values := map[string]string{}
	var statements strings.Builder
	for _, p := range n.kids {
		if p.kind == kSpread {
			code, st := e.expr(p.kids[0], nil)
			from, fromParams, ok := e.shape(st)
			if !ok {
				return e.fail(p, "only a record can be spread")
			}
			name := e.temp()
			statements.WriteString(name + " := " + code + "\n_ = " + name + "\n")
			for _, f := range from {
				i := slices.IndexFunc(fields, func(w field) bool { return w.ts == f.ts })
				if i < 0 {
					continue
				}
				value, ok := e.converted(name+"."+exported(f.ts), substitute(f.typ, fromParams, st.Args), substitute(fields[i].typ, params, t.Args))
				if !ok {
					return e.fail(p, "field `%s` has a different shape in the result", f.ts)
				}
				values[f.ts] = value
			}
			continue
		}
		key := p.kids[0].text
		i := slices.IndexFunc(fields, func(w field) bool { return w.ts == key })
		if i < 0 {
			return e.fail(p, "the result has no field `%s`", key)
		}
		ft := substitute(fields[i].typ, params, t.Args)
		code, got := e.value(p.kids[len(p.kids)-1], ft)
		name := e.temp()
		statements.WriteString(name + " := " + code + "\n")
		values[key] = name
		_ = got
	}
	var out []string
	for _, f := range fields {
		v, ok := values[f.ts]
		if !ok {
			return e.fail(n, "field `%s` has no value here", f.ts)
		}
		out = append(out, exported(f.ts)+": "+v)
	}
	body := statements.String()
	return e.block(t, func() { e.line("%sreturn %s{%s}", body, t, strings.Join(out, ", ")) }), t
}
