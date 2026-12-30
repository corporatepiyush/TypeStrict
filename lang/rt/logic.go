// Unification search, after miniKanren: answers come as a stream that interleaves branches,
// so one that goes on for ever does not starve the others. A step limit makes every query end.
package rt

import (
	"bytes"
	"encoding/json/jsontext"
	"slices"
	"strconv"
)

// Term is a variable, an atom (the JSON it would be written as), a record, a list or nil.
type Term struct{ v any }

// variable is an unknown in a logic query.
type variable struct{ id int }

// atom is a constant term.
type atom string

// termObject is a record term, keys sorted so two can be unified in step.
type termObject struct {
	keys   []string // sorted
	values []Term
}

// cons and empty make list terms.
type cons struct{ head, tail Term }
type empty struct{}

// solver hands out fresh variables for one query.
type solver struct{ variables int }

// variable makes a new unknown.
func (s *solver) variable() Term { s.variables++; return Term{variable{s.variables}} }

// bindings is a persistent map from variables to terms: a trie, sharing all but one path.
type bindings struct {
	value Term
	bound bool
	kids  [4]*bindings // narrow: a path is longer, but each node copied is 56 bytes and not 136
}

// get looks up a binding in a persistent trie, so each search branch shares its parent's.
func (b *bindings) get(id int) (Term, bool) {
	for ; b != nil && id > 0; id >>= 2 {
		b = b.kids[id&3]
	}
	if b == nil || !b.bound {
		return Term{}, false
	}
	return b.value, true
}

// with returns the bindings plus one more, leaving the old ones for other branches.
func (b *bindings) with(id int, t Term) *bindings {
	out := &bindings{}
	if b != nil {
		*out = *b
	}
	if id == 0 {
		out.value, out.bound = t, true
	} else {
		out.kids[id&3] = out.kids[id&3].with(id>>2, t)
	}
	return out
}

// walk follows a chain of variables to what it stands for.
func (b *bindings) walk(t Term) Term {
	for {
		v, ok := t.v.(variable)
		if !ok {
			return t
		}
		next, ok := b.get(v.id)
		if !ok {
			return t
		}
		t = next
	}
}

// occurs stops a variable being bound to a term that contains it.
func (b *bindings) occurs(v variable, t Term) bool {
	switch x := b.walk(t).v.(type) {
	case variable:
		return x == v
	case cons:
		return b.occurs(v, x.head) || b.occurs(v, x.tail)
	case termObject:
		return slices.ContainsFunc(x.values, func(t Term) bool { return b.occurs(v, t) })
	}
	return false
}

// unify makes two terms equal by binding variables, or reports that nothing can.
func (b *bindings) unify(one, other Term) (*bindings, bool) {
	one, other = b.walk(one), b.walk(other)
	if v, ok := one.v.(variable); ok {
		if w, ok := other.v.(variable); ok && w == v {
			return b, true
		}
		if b.occurs(v, other) {
			return nil, false
		}
		return b.with(v.id, other), true
	}
	if _, ok := other.v.(variable); ok {
		return b.unify(other, one)
	}
	switch x := one.v.(type) {
	case atom:
		y, ok := other.v.(atom)
		return b, ok && x == y
	case empty:
		_, ok := other.v.(empty)
		return b, ok
	case cons:
		y, ok := other.v.(cons)
		if !ok {
			return nil, false
		}
		if b, ok = b.unify(x.head, y.head); !ok {
			return nil, false
		}
		return b.unify(x.tail, y.tail)
	case termObject:
		y, ok := other.v.(termObject)
		if !ok || !slices.Equal(x.keys, y.keys) {
			return nil, false
		}
		for i := range x.values {
			if b, ok = b.unify(x.values[i], y.values[i]); !ok {
				return nil, false
			}
		}
		return b, true
	}
	return nil, false
}

// A search is nothing, an answer and the rest, or work not yet done.
type search interface{ isSearch() }

// found is a solution plus the rest of the search.
type found struct {
	b    *bindings
	rest search
}

// waiting is a search step not yet run, which lets infinite branches share time.
type waiting func() search

// The two kinds of search state.
func (*found) isSearch()  {}
func (waiting) isSearch() {}

// Goal is a relation to satisfy, the building block of a logic query.
type Goal struct {
	run func(*solver, *bindings) search
}

// interleave alternates two searches, so an endless branch cannot starve the other.
func interleave(a, b search) search {
	switch x := a.(type) {
	case nil:
		return b
	case waiting:
		return waiting(func() search { return interleave(b, x()) })
	default:
		f := x.(*found)
		return &found{f.b, interleave(f.rest, b)}
	}
}

// then continues each solution of a search with another goal.
func then(s *solver, a search, g Goal) search {
	switch x := a.(type) {
	case nil:
		return nil
	case waiting:
		return waiting(func() search { return then(s, x(), g) })
	default:
		f := x.(*found)
		return interleave(g.run(s, f.b), waiting(func() search { return then(s, f.rest, g) }))
	}
}

// Same requires two terms to unify.
func Same(one, other Term) Goal {
	return Goal{func(_ *solver, b *bindings) search {
		if next, ok := b.unify(one, other); ok {
			return &found{next, nil}
		}
		return nil
	}}
}

// AllOf requires every goal.
func AllOf(goals ...Goal) Goal {
	return Goal{func(s *solver, b *bindings) search {
		var out search = &found{b, nil}
		for _, g := range goals {
			out = then(s, out, g)
		}
		return out
	}}
}

// AnyOf tries each goal.
func AnyOf(goals ...Goal) Goal {
	return Goal{func(s *solver, b *bindings) search {
		var out search
		for _, g := range slices.Backward(goals) {

			out = interleave(waiting(func() search { return g.run(s, b) }), out)
		}
		return out
	}}
}

// Fresh introduces a new unknown.
func Fresh(use func(Term) Goal) Goal {
	return Goal{func(s *solver, b *bindings) search {
		return waiting(func() search { return use(s.variable()).run(s, b) })
	}}
}

// Delayed builds a goal only when reached, which recursive relations need.
func Delayed(goal func() Goal) Goal {
	return Goal{func(s *solver, b *bindings) search {
		return waiting(func() search { return goal().run(s, b) })
	}}
}

// Word is a text constant.
func Word(text string) Term {
	quoted, err := jsontext.AppendQuote(nil, text)
	if err != nil {
		Trap("a word that is not text")
	}
	return Term{atom(quoted)}
}

// Constructors of number, boolean and list terms.
func Num(v Int) Term               { return Term{atom(v.Show())} }
func Flag(v bool) Term             { return Term{atom(strconv.FormatBool(v))} }
func EmptyList() Term              { return Term{empty{}} }
func Prepend(head, tail Term) Term { return Term{cons{head, tail}} }

// Fields is a record term, for matching data by shape.
func Fields(parts map[string]Term) Term {
	o := termObject{}
	for k := range parts {
		o.keys = append(o.keys, k)
	}
	slices.Sort(o.keys)
	for _, k := range o.keys {
		o.values = append(o.values, parts[k])
	}
	return Term{o}
}

// Known turns a value into a term by way of its JSON, which the schema writes.
func Known[T any](schema Schema[T], value T) Term {
	d := jsontext.NewDecoder(bytes.NewReader([]byte(schema.Encode(value))))
	return readTerm(d)
}

// readTerm turns JSON into a term, so query facts can come from data.
func readTerm(d *jsontext.Decoder) Term {
	must := func(err error) {
		if err != nil {
			Trap("known: " + err.Error())
		}
	}
	switch d.PeekKind() {
	case '{':
		_, err := d.ReadToken()
		must(err)
		parts := map[string]Term{}
		for d.PeekKind() != '}' {
			key, err := d.ReadToken()
			must(err)
			name := key.String()
			parts[name] = readTerm(d)
		}
		_, err = d.ReadToken()
		must(err)
		return Fields(parts)
	case '[':
		_, err := d.ReadToken()
		must(err)
		var items []Term
		for d.PeekKind() != ']' {
			items = append(items, readTerm(d))
		}
		_, err = d.ReadToken()
		must(err)
		out := EmptyList()
		for _, item := range slices.Backward(items) {
			out = Prepend(item, out)
		}
		return out
	}
	raw, err := d.ReadValue()
	must(err)
	return Term{atom(raw)}
}

// write spells a term as JSON with a size budget to prevent exponential DAG blowup (`RT22`);
// false if part of it is still unknown.
func (b *bindings) write(out []byte, t Term) ([]byte, bool) {
	if len(out) > maxInput {
		Trap("logic: solved term exceeds maximum size")
	}
	switch x := b.walk(t).v.(type) {
	case atom:
		return append(out, x...), true
	case empty:
		return append(out, '[', ']'), true
	case cons:
		out = append(out, '[')
		for first := true; ; first = false {
			if len(out) > maxInput {
				Trap("logic: solved term exceeds maximum size")
			}
			if !first {
				out = append(out, ',')
			}
			var ok bool
			if out, ok = b.write(out, x.head); !ok {
				return out, false
			}
			switch rest := b.walk(x.tail).v.(type) {
			case cons:
				x = rest
			case empty:
				return append(out, ']'), true
			default:
				return out, false
			}
		}
	case termObject:
		out = append(out, '{')
		for i, k := range x.keys {
			if len(out) > maxInput {
				Trap("logic: solved term exceeds maximum size")
			}
			if i > 0 {
				out = append(out, ',')
			}
			var err error
			out, err = jsontext.AppendQuote(out, k)
			if err != nil {
				Trap("logic: invalid field key")
			}
			out = append(out, ':')
			var ok bool
			if out, ok = b.write(out, x.values[i]); !ok {
				return out, false
			}
		}
		return append(out, '}'), true
	}
	return out, false
}

// read turns a solved term back into a typed value.
func read[T any](b *bindings, schema Schema[T], t Term, who string) T {
	text, ok := b.write(nil, t)
	if !ok {
		Trap(who + ": part of the value is still unknown; put the goals that determine it first")
	}
	r := schema.Decode(Untrusted{text})
	if r.IsErr {
		Trap(who + ": a term does not have the shape of its type")
	}
	return r.Value
}

// Holds filters solutions with an ordinary predicate.
func Holds[T any](t Term, schema Schema[T], test func(T) bool) Goal {
	return Goal{func(_ *solver, b *bindings) search {
		if test(read(b, schema, t, "holds")) {
			return &found{b, nil}
		}
		return nil
	}}
}

// Solve runs a query, returning at most `most` answers within an effort limit, so it always ends.
func Solve[T any](schema Schema[T], most, effort Int, query func(Term) Goal) Result[List[T]] {
	s := &solver{}
	q := s.variable()
	var answers []T
	out := query(q).run(s, nil)
	for steps := Int(0); Int(len(answers)) < most; {
		switch x := out.(type) {
		case nil:
			return Ok(List[T]{Items: answers})
		case waiting:
			if steps++; steps > effort {
				return Err[List[T]](List[T]{Items: answers})
			}
			out = x()
		case *found:
			answers = append(answers, read(x.b, schema, q, "solve"))
			out = x.rest
		}
	}
	return Ok(List[T]{Items: answers})
}
