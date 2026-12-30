// The run-time half of schemas written from types.
package rt

import (
	"encoding/json/jsontext"
	"slices"
)

// RangeSchema accepts an integer from lo to hi, both included.
func RangeSchema(lo, hi Int) Schema[Int] {
	s := IntSchema
	s.make = func(g *gen) (Int, bool) { return g.within(lo, hi), true }
	read := s.read
	s.read = func(raw jsontext.Value, field string) (Int, DecodeError) {
		v, e := read(raw, field)
		if e == nil && (v < lo || v > hi) {
			return 0, Invalid{field}
		}
		return v, e
	}
	return s
}

// SizedSchema accepts an integer that fits the narrower type, from low to high.
func SizedSchema[T ~int8 | ~int16 | ~int32 | ~uint8 | ~uint16 | ~uint32](low, high Int) Schema[T] {
	s := RangeSchema(low, high)
	return Schema[T]{
		make: func(g *gen) (T, bool) {
			v, ok := s.make(g)
			return T(v), ok
		},
		read: func(raw jsontext.Value, field string) (T, DecodeError) {
			v, e := s.read(raw, field)
			return T(v), e
		},
		write: func(b []byte, v T) []byte { return s.write(b, Int(v)) },
	}
}

// Alternative is one member of a union of unlike values: the kind of JSON value it is written
// as, and how it is read, written and made up.
type Alternative struct {
	kind  byte
	read  func(raw jsontext.Value, field string) (any, DecodeError)
	write func([]byte, any) ([]byte, bool)
	make  func(g *gen) (any, bool)
}

// Alt is the member of a union of unlike values that s reads.
func Alt[T any](kind byte, s Schema[T]) Alternative {
	return Alternative{
		kind: kind,
		read: func(raw jsontext.Value, field string) (any, DecodeError) {
			v, e := s.read(raw, field)
			return v, e
		},
		write: func(b []byte, v any) ([]byte, bool) {
			x, ok := v.(T)
			if !ok {
				return b, false
			}
			return s.write(b, x), true
		},
		make: func(g *gen) (any, bool) {
			v, ok := s.make(g)
			return v, ok
		},
	}
}

// OneOfSchema reads a value by the kind of JSON it is: a number, a string, a boolean, an array
// or an object, one member for each.
func OneOfSchema(alts ...Alternative) Schema[any] {
	return Schema[any]{
		make: func(g *gen) (any, bool) {
			from := g.r.IntN(len(alts))
			for i := range alts {
				if v, ok := alts[(from+i)%len(alts)].make(g); ok {
					return v, true
				}
			}
			return nil, false
		},
		write: func(b []byte, v any) []byte {
			for _, a := range alts {
				if out, ok := a.write(b, v); ok {
					return out
				}
			}
			Unreachable()
			return nil
		},
		read: func(raw jsontext.Value, field string) (any, DecodeError) {
			kind := byte(raw.Kind())
			if kind == 'f' {
				kind = 't'
			}
			for _, a := range alts {
				if a.kind == kind {
					return a.read(raw, field)
				}
			}
			return nil, WrongType{field}
		},
	}
}

// Boxed is the schema of a record held by pointer, as one that holds itself is.
func Boxed[T any](s Schema[T]) Schema[*T] {
	return Schema[*T]{
		make: func(g *gen) (*T, bool) {
			v, ok := s.make(g)
			return &v, ok
		},
		read: func(raw jsontext.Value, field string) (*T, DecodeError) {
			v, e := s.read(raw, field)
			if e != nil {
				return nil, e
			}
			return &v, nil
		},
		write: func(b []byte, v *T) []byte { return s.write(b, *v) },
	}
}

// Later stands for a schema that is still being built: a type that contains itself.
func Later[T any](s *Schema[T]) Schema[T] {
	return Schema[T]{
		make: func(g *gen) (T, bool) {
			var none T
			if g.depth >= deepestValue {
				return none, false
			}
			g.depth++
			defer func() { g.depth-- }()
			return s.make(g)
		},
		read:   func(raw jsontext.Value, field string) (T, DecodeError) { return s.read(raw, field) },
		write:  func(b []byte, v T) []byte { return s.write(b, v) },
		tagged: func(b []byte, v T, tag string) []byte { return s.tagged(b, v, tag) },
	}
}

// UnionCase is one tagged member of a union schema.
type UnionCase[U any] struct {
	tag   string
	read  func(raw jsontext.Value, field string) (U, DecodeError)
	write func([]byte, U) ([]byte, bool)
	make  func(g *gen) (U, bool)
}

// Case is one variant of a tagged union schema.
func Case[U, V any](tag string, s Schema[V], up func(V) U, down func(U) (V, bool)) UnionCase[U] {
	return UnionCase[U]{
		tag: tag,
		make: func(g *gen) (U, bool) {
			v, ok := s.make(g)
			if !ok {
				var none U
				return none, false
			}
			return up(v), true
		},
		read: func(raw jsontext.Value, field string) (U, DecodeError) {
			v, e := s.read(raw, field)
			if e != nil {
				var none U
				return none, e
			}
			return up(v), nil
		},
		write: func(b []byte, u U) ([]byte, bool) {
			v, ok := down(u)
			if !ok {
				return b, false
			}
			return s.tagged(b, v, tag), true
		},
	}
}

// UnionSchema reads the `tag` member first and then the members that case has.
func UnionSchema[U any](cases ...UnionCase[U]) Schema[U] { return UnionBy("tag", cases...) }

// UnionBy is the schema of a union told apart by another field.
func UnionBy[U any](by string, cases ...UnionCase[U]) Schema[U] { return unionBy(by, false, cases) }

// UnionByBare is UnionBy where the telling field is a boolean or a number, not a string.
func UnionByBare[U any](by string, cases ...UnionCase[U]) Schema[U] { return unionBy(by, true, cases) }

func unionBy[U any](by string, bare bool, cases []UnionCase[U]) Schema[U] {
	return Schema[U]{
		make: func(g *gen) (U, bool) { // any case, and the others in turn where it went too deep
			from := g.r.IntN(len(cases))
			for i := range cases {
				if v, ok := cases[(from+i)%len(cases)].make(g); ok {
					return v, true
				}
			}
			var none U
			return none, false
		},
		write: func(b []byte, u U) []byte {
			for _, c := range cases {
				if out, ok := c.write(b, u); ok {
					return out
				}
			}
			Unreachable()
			return nil
		},
		read: func(raw jsontext.Value, field string) (U, DecodeError) {
			var none U
			if raw.Kind() != '{' {
				return none, WrongType{field}
			}
			var tag jsontext.Value
			members(raw, func(name, value jsontext.Value) bool {
				if quoted(name, by) {
					tag = value
					return false
				}
				return true
			})
			if tag == nil {
				return none, Missing{within(field, by)}
			}
			k := tag.Kind()
			if bare == (k == '"') || k == '{' || k == '[' || k == 'n' {
				return none, WrongType{within(field, by)}
			}
			if bare && len(cases) > 0 {
				wantBool := cases[0].tag == "true" || cases[0].tag == "false"
				gotBool := k == 't' || k == 'f'
				if wantBool != gotBool {
					return none, WrongType{within(field, by)}
				}
			}
			for _, c := range cases {
				if bare && string(tag) == c.tag || !bare && quoted(tag, c.tag) {
					return c.read(raw, field)
				}
			}
			return none, Invalid{within(field, by)}
		},
	}
}

// Between parses a number into a range.
func Between(v, lo, hi Int) Option[Int] {
	if v < lo || v > hi {
		return None[Int]()
	}
	return Some(v)
}

// EnumSchema accepts exactly the listed strings.
func EnumSchema(values ...string) Schema[string] {
	s := TextSchema
	s.make = func(g *gen) (string, bool) { return values[g.r.IntN(len(values))], true }
	read := s.read
	s.read = func(raw jsontext.Value, field string) (string, DecodeError) {
		v, e := read(raw, field)
		if e == nil && !slices.Contains(values, v) {
			return "", Invalid{field}
		}
		return v, e
	}
	return s
}

// DictSchema reads an object with any member names; duplicates were refused with the document.
func DictSchema[V any](item Schema[V]) Schema[Dict[string, V]] {
	return Schema[Dict[string, V]]{
		make: func(g *gen) (Dict[string, V], bool) {
			out := NewDict[string, V](TextOrd)
			for range g.r.IntN(g.size/3 + 2) {
				if v, ok := item.make(g); ok {
					out.Put(g.word(), v)
				}
			}
			return out, true
		},
		write: func(b []byte, d Dict[string, V]) []byte {
			b = append(b, '{')
			first := true
			d.root.each(func(k string, v V) bool { // in the keys' order
				if !first {
					b = append(b, ',')
				}
				first = false
				b = item.write(append(appendText(b, k), ':'), v)
				return true
			})
			return append(b, '}')
		},
		read: func(raw jsontext.Value, field string) (Dict[string, V], DecodeError) {
			out := NewDict[string, V](TextOrd)
			if raw.Kind() != '{' {
				return out, WrongType{field}
			}
			var failed DecodeError
			members(raw, func(name, part jsontext.Value) bool {
				key, err := jsontext.AppendUnquote(nil, name)
				if err != nil {
					failed = SyntaxError{}
					return false
				}
				v, e := item.read(part, within(field, string(key)))
				if e != nil {
					failed = e
					return false
				}
				out.Put(string(key), v)
				return true
			})
			return out, failed
		},
	}
}
