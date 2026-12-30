// Pattern matching. tsc has already checked that the chain handles every value and that no
// case is dead (prelude/choose.d.ts); what is left is to write the tests as `if`s.
package main

import (
	"slices"
	"strconv"
	"strings"
)

// choiceArm is one `case`, `when` or `else` of a `match` chain.
type choiceArm struct{ pattern, guard, fn *node } // no pattern: `else`

// chain reads `match(value).case(p, f).when(p, g, f) ... .end()` or `... .else(f)`.
func chain(n *node) (value *node, arms []choiceArm, ok bool) {
	recv, name, args, ok := isCall(n, "end", "else")
	if !ok {
		return nil, nil, false
	}
	if name == "else" && len(args) == 1 {
		arms = append(arms, choiceArm{fn: args[0]})
	}
	for {
		for recv.kind == kParen {
			recv = recv.kids[0]
		}
		if recv.kind == kCall && recv.kids[0].kind == kIdentifier && recv.kids[0].text == chainOpener {
			slices.Reverse(arms)
			return callArgs(recv)[0], arms, true
		}
		next, name, args, ok := isCall(recv, "case", "when")
		if !ok {
			return nil, nil, false
		}
		arm := choiceArm{pattern: args[0], fn: args[len(args)-1]}
		if name == "when" {
			arm.guard = args[1]
		}
		arms = append(arms, arm)
		recv = next
	}
}

// chooseArms writes the tests in order. body writes what an arm does once it is chosen;
// every arm leaves the function or starts the next turn of its loop.
func (e *emitter) chooseArms(value *node, arms []choiceArm, body func(p arrow)) {
	code, t := e.expr(value, nil)
	subject := e.temp()
	e.line("%s := %s\n_ = %s", subject, code, subject)
	complete := true
	for _, arm := range arms {
		run := func(found string, ft *Type) {
			e.scope(func() {
				call := func(fn *node, then func(p arrow)) {
					p := parts(fn)
					e.scope(func() {
						if len(p.params) > 0 {
							e.line("%s", e.bindParam(p.params[0], found, ft))
						}
						then(p)
					})
				}
				if fn := arm.fn; fn.kind != kArrowFn {
					e.fail(fn, "write the arm as an arrow function")
					return
				}
				if arm.guard == nil {
					call(arm.fn, body)
					return
				}
				if arm.guard.kind != kArrowFn {
					e.fail(arm.guard, "write the guard as an arrow function")
					return
				}
				call(arm.guard, func(p arrow) {
					held, _ := e.expr(p.body, simple(tBool))
					e.line("if %s {", held)
					call(arm.fn, body)
					e.line("}")
				})
			})
		}
		if arm.pattern == nil {
			e.line("{")
			run(subject, t)
			e.line("}")
			complete = false
			return
		}
		e.line("{")
		e.match1(arm.pattern, subject, t, run)
		e.line("}")
	}
	if complete {
		e.line("rt.Unreachable()\npanic(0)")
	}
}

// match1 writes the tests of one pattern against a value, and calls then where all passed,
// with the value as narrowed as Go can say it.
func (e *emitter) match1(p *node, value string, t *Type, then func(string, *Type)) {
	for p.kind == kParen {
		p = p.kids[0]
	}
	literal := func(code string) {
		e.line("if %s == %s {", value, code)
		then(value, t)
		e.line("}")
	}
	switch p.kind {
	case kIdentifier:
		if p.text == "anything" {
			then(value, t)
			return
		}
	case kString, kPlainText:
		literal(strconv.Quote(p.text))
		return
	case kTrue, kFalse:
		literal(map[int]string{kTrue: "true", kFalse: "false"}[p.kind])
		return
	case kNumber, kPrefixUnary, kWhole:
		// Strict numeric-literal guard (`C3`): kPrefixUnary must ONLY be a negative numeric
		// literal (`-42`, `-3.14`), never arbitrary `!expr` or comment-smuggled expressions.
		if p.kind == kPrefixUnary {
			if p.op != kMinus || len(p.kids) != 1 || (p.kids[0].kind != kNumber && p.kids[0].kind != kWhole) {
				e.fail(p, "a pattern must be a literal value, not an expression")
				return
			}
		}
		text := strings.ReplaceAll(e.sourceOf(p), " ", "")
		if !isNumericPattern(text) {
			e.fail(p, "a numeric pattern must be a valid number literal, not `%s`", text)
			return
		}
		switch {
		case t.K == tInt:
			literal("rt." + t.Name + "(" + text + ")")
		case t.K == tAny && (strings.Contains(text, ".") || strings.ContainsAny(text, "eE")): // held as `any`: the constant has to say what it is
			literal("float64(" + text + ")")
		case t.K == tAny:
			literal("rt.Int(" + text + ")")
		default:
			literal(text)
		}
		return
	case kCall:
		if p.kids[0].text == "either" {
			held := e.temp()
			e.line("%s := false", held)
			for _, option := range callArgs(p) {
				e.line("{")
				e.match1(option, value, t, func(string, *Type) { e.line("%s = true", held) })
				e.line("}")
			}
			e.line("if %s {", held)
			then(value, t)
			e.line("}")
			return
		}
	case kObjectLit:
		e.matchObject(p, value, t, then)
		return
	case kArrayLit: // a tuple, position by position
		have, params, ok := e.shape(t)
		if !ok || len(have) != len(p.kids) || len(have) == 0 || have[0].ts != "0" {
			e.fail(p, "a pattern in brackets is for a tuple with as many parts")
			return
		}
		var part func(i int)
		part = func(i int) {
			if i == len(p.kids) {
				then(value, t)
				return
			}
			e.match1(p.kids[i], value+"."+exported(have[i].ts), substitute(have[i].typ, params, t.Args), func(string, *Type) { part(i + 1) })
		}
		part(0)
		return
	}
	e.fail(p, "a pattern is a literal, `{ field: pattern }`, `[pattern, ...]`, `either(...)` or `anything`")
}

// matchObject compiles an object pattern into the tag test and the field bindings.
func (e *emitter) matchObject(p *node, value string, t *Type, then func(string, *Type)) {
	var tag *node
	var rest []*node
	disc := "tag"
	if u := e.unionByName(t.Name); u != nil && t.K == tUnion {
		disc = u.disc()
	}
	said := "" // the case named, as the discriminant is written
	for _, prop := range p.kids {
		value := prop.kids[len(prop.kids)-1]
		if text, _, ok := constantText(value); ok && prop.kids[0].text == disc && !e.recordHas(t, disc) {
			tag, said = value, text
		} else {
			rest = append(rest, prop)
		}
	}
	// fields tests the other members, one inside the other
	var fields func(i int, value string, t *Type)
	fields = func(i int, value string, t *Type) {
		if i == len(rest) {
			then(value, t)
			return
		}
		name, inner := rest[i].kids[0].text, rest[i].kids[len(rest[i].kids)-1]
		access, ft := "", simple(tUnknown)
		switch {
		case (t.K == tOption || t.K == tResult) && name == "value":
			access, ft = value+".Value", t.elem()
		case t.K == tResult && name == "error":
			access, ft = value+".Err", simple(tAny)
			if t.Fails != nil && t.Fails.known() && !hasParam(t.Fails) {
				access, ft = value+".Err.("+t.Fails.String()+")", t.Fails
			}
		default:
			have, params, ok := e.shape(t)
			at := slices.IndexFunc(have, func(f field) bool { return f.ts == name })
			if !ok || at < 0 {
				e.fail(rest[i], "say which case with `tag` before naming `%s`", name)
				return
			}
			access, ft = value+"."+exported(name), substitute(have[at].typ, params, t.Args)
		}
		e.match1(inner, access, ft, func(string, *Type) { fields(i+1, value, t) })
	}
	if tag == nil {
		if t.K == tRecord || t.K == tVariant {
			fields(0, value, t)
			return
		}
		e.fail(p, "say which case with `tag`")
		return
	}
	switch t.K {
	case tOption:
		if said == "some" {
			e.line("if %s.Some {", value)
		} else {
			e.line("if !%s.Some {", value)
		}
		fields(0, value, t)
		e.line("}")
		return
	case tResult:
		if said == "ok" {
			e.line("if !%s.IsErr {", value)
		} else {
			e.line("if %s.IsErr {", value)
		}
		fields(0, value, t)
		e.line("}")
		return
	case tRecord, tVariant: // already known to be this case
		fields(0, value, t)
		return
	}
	if t.K == tUnion {
		if u := e.unionByName(t.Name); u != nil && u.nilLeaf {
			if said == u.emptyVar.tag {
				e.line("if %s == nil {", value)
				fields(0, value, &Type{K: tVariant, Name: u.emptyVar.goName, GoType: u.name})
				e.line("}")
				return
			}
			if said == u.payloadVar.tag {
				e.line("if %s != nil {", value)
				fields(0, value, &Type{K: tVariant, Name: u.payloadVar.goName, GoType: u.name})
				e.line("}")
				return
			}
		}
	}
	// a union, or an error held as `any`: find the case by its tag
	var found []*variant
	var args []*Type
	for name, u := range e.reg.unions {
		if t.K == tUnion && u.name != t.Name && name != t.Name {
			continue
		}
		for _, v := range u.variants {
			if v.tag == said {
				found, args = append(found, v), t.Args
			}
		}
	}
	if len(found) != 1 {
		e.fail(p, "cannot tell which union the case `%s` belongs to here", said)
		return
	}
	narrowed := &Type{K: tVariant, Name: found[0].goName, Args: args}
	held, ok := e.temp(), e.temp()
	e.line("if %s, %s := any(%s).(%s); %s {\n_ = %s", held, ok, value, narrowed, ok, held)
	fields(0, held, narrowed)
	e.line("}")
}

// choose_ writes a chain as an expression.
func (e *emitter) choose_(n, value *node, arms []choiceArm, want *Type) (string, *Type) {
	t := e.choose(n, want)
	return e.block(t, func() {
		e.chooseArms(value, arms, func(p arrow) { e.into(p.body, t, toReturn) })
	}), t
}

// narrowed says which one case of a union the checker knows a value to be.
func (e *emitter) narrowed(object *node, t *Type) (*variant, *Type) {
	parsed := parseType(e.printed(e.typeOf(object).ID))
	if parsed.op != "object" {
		return nil, nil
	}
	u := e.unionByName(t.Name)
	for _, m := range parsed.members {
		if u != nil && m.name == u.disc() && (m.typ.op == "literal" || m.typ.name == "true" || m.typ.name == "false") {
			for _, v := range u.variants {
				if v.tag == strings.Trim(m.typ.name, `"'`) {
					nt := &Type{K: tVariant, Name: v.goName, Args: t.Args}
					if u.nilLeaf {
						nt.GoType = u.name
					}
					return v, nt
				}
			}
		}
	}
	return nil, nil
}
