// Outside data gets in only through a Schema: strict about every field.
package rt

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unsafe"
)

// Untrusted is input that can only be used by decoding it against a schema. Its bytes are written
// by whoever read them in and never after, so decoded text may point into them.
type Untrusted struct{ data []byte }

// DecodeError says why outside data did not fit, so callers can answer precisely.
type DecodeError interface{ isDecodeError() }
type SyntaxError struct{}
type Missing struct{ Field string }
type Unexpected struct{ Field string }
type Duplicate struct{ Field string }
type WrongType struct{ Field string }
type Invalid struct{ Field string }
type TooLarge struct{}

// The kinds of decode failure.
func (SyntaxError) isDecodeError() {}
func (Missing) isDecodeError()     {}
func (Unexpected) isDecodeError()  {}
func (Duplicate) isDecodeError()   {}
func (WrongType) isDecodeError()   {}
func (Invalid) isDecodeError()     {}
func (TooLarge) isDecodeError()    {}

// Schema decodes and encodes one type; parse, don't validate.
type Schema[T any] struct {
	read     func(raw jsontext.Value, field string) (T, DecodeError)
	write    func(b []byte, v T) []byte // appends the value's JSON
	absent   func(T) bool               // of an optional field: nothing to write
	tagged   func(b []byte, v T, tag string) []byte
	optional bool
	make     func(g *gen) (T, bool) // a value made up, or none where the type went too deep
}

// Decode checks size, then reads a value of the type or says which field is wrong.
func (s Schema[T]) Decode(input Untrusted) Result[T] {
	if len(input.data) > maxInput {
		return Err[T](TooLarge{})
	}
	raw := jsontext.Value(input.data)
	if !raw.IsValid() {
		// IsValid also refuses duplicate names; tell the two apart.
		if raw.IsValid(jsontext.AllowDuplicateNames(true)) {
			return Err[T](Duplicate{twice(raw)})
		}
		return Err[T](SyntaxError{})
	}
	// RT1: trim outer JSON whitespace (SP/HTAB/CR/LF) after IsValid so top-level `"  123  "`
	// or `"  \"hi\"  "` never corrupts scalar/string decoding.
	raw = bytes.Trim(raw, " \t\r\n")
	v, e := s.read(raw, "")
	if e != nil {
		return Err[T](e)
	}
	return Ok(v)
}

// prependField builds nested decode error paths bottom-up in O(D) time without re-parsing
// the failed JSON subtree (eliminates RT2's O(4^D) exponential CPU DoS on nested errors).
func prependField(e DecodeError, prefix string) DecodeError {
	if prefix == "" || e == nil {
		return e
	}
	join := func(inner string) string {
		if inner == "" {
			return prefix
		}
		if strings.HasPrefix(inner, "[") {
			return prefix + inner
		}
		return prefix + "." + inner
	}
	switch x := e.(type) {
	case Missing:
		return Missing{join(x.Field)}
	case Unexpected:
		return Unexpected{join(x.Field)}
	case Duplicate:
		return Duplicate{join(x.Field)}
	case WrongType:
		return WrongType{join(x.Field)}
	case Invalid:
		return Invalid{join(x.Field)}
	}
	return e
}

// Encode writes JSON with a fixed key order, so equal values give equal text.
func (s Schema[T]) Encode(v T) string {
	return string(s.write(nil, v))
}

// appendText appends a string as JSON writes it.
func appendText(b []byte, s string) []byte {
	out, err := jsontext.AppendQuote(b, s)
	if err != nil {
		Trap("encode: " + err.Error())
	}
	return out
}

// Refine adds a rule the decoded value must satisfy.
func (s Schema[T]) Refine(rule Refinement[T]) Schema[T] {
	inner, made := s.read, s.make
	s.make = func(g *gen) (T, bool) { // made until the rule takes one, within reason
		for range refusals {
			if v, ok := made(g); ok && rule.holds(v) {
				return v, true
			}
		}
		var none T
		return none, false
	}
	s.read = func(raw jsontext.Value, field string) (T, DecodeError) {
		v, e := inner(raw, field)
		if e == nil && !rule.holds(v) {
			return v, Invalid{field}
		}
		return v, e
	}
	return s
}

// scalar builds the schema of a single JSON kind.
func scalar[T any](kind jsontext.Kind, parse func(jsontext.Value) (T, bool), write func([]byte, T) []byte, make func(*gen) T) Schema[T] {
	return Schema[T]{write: write, make: func(g *gen) (T, bool) { return make(g), true }, read: func(raw jsontext.Value, field string) (T, DecodeError) {
		var zero T
		k := raw.Kind()
		if k != kind && !(kind == 't' && k == 'f') {
			return zero, WrongType{field}
		}
		v, ok := parse(raw)
		if !ok {
			return zero, WrongType{field}
		}
		return v, nil
	}}
}

var TextSchema = scalar('"', func(raw jsontext.Value) (string, bool) {
	if n := len(raw); n >= 2 && bytes.IndexByte(raw, '\\') < 0 {
		// RT16: clone small strings out of large (>64 KiB) Untrusted buffers so retaining a
		// tiny field never pins a 16 MiB request buffer in memory; zero-copy otherwise.
		if n <= 4096 && cap(raw) > 65536 {
			return string(raw[1 : n-1]), true
		}
		return unsafe.String(unsafe.SliceData(raw[1:n-1]), n-2), true
	}
	decoded, err := jsontext.AppendUnquote(nil, raw)
	return string(decoded), err == nil
}, appendText, (*gen).word)

var IntSchema = scalar('0', func(raw jsontext.Value) (Int, bool) {
	n, err := strconv.ParseInt(string(raw), 10, 64)
	return Int(n), err == nil
}, func(b []byte, n Int) []byte { return strconv.AppendInt(b, int64(n), 10) }, (*gen).whole)

var BoolSchema = scalar('t', func(raw jsontext.Value) (bool, bool) {
	return string(raw) == "true", true
}, strconv.AppendBool, func(g *gen) bool { return g.r.IntN(2) == 0 })

var FloatSchema = scalar('0', func(raw jsontext.Value) (float64, bool) {
	f, err := strconv.ParseFloat(string(raw), 64)
	return f, err == nil && Finite(f).Some
}, func(b []byte, f float64) []byte {
	text, err := json.Marshal(f)
	if err != nil {
		Trap("encode: " + err.Error())
	}
	return append(b, text...)
}, func(g *gen) float64 { return float64(g.whole()) / float64(1+3*g.r.IntN(2)) })

// ListSchema decodes arrays.
func ListSchema[T any](item Schema[T]) Schema[List[T]] {
	// items are gathered in a buffer that is used again, and the list is made once at its size
	buffers := sync.Pool{New: func() any { return new([]T) }}
	return Schema[List[T]]{
		make: func(g *gen) (List[T], bool) {
			var out []T
			for range g.r.IntN(g.size/2 + 2) {
				v, ok := item.make(g)
				if !ok {
					break
				}
				out = append(out, v)
			}
			return List[T]{Items: out}, true
		},
		write: func(b []byte, l List[T]) []byte {
			b = append(b, '[')
			for i, x := range l.Items {
				if i > 0 {
					b = append(b, ',')
				}
				b = item.write(b, x)
			}
			return append(b, ']')
		},
		read: func(raw jsontext.Value, field string) (List[T], DecodeError) {
			if raw.Kind() != '[' {
				return List[T]{}, WrongType{field}
			}
			buffer := buffers.Get().(*[]T)
			out := (*buffer)[:0]
			defer func() {
				clear(out) // hold on to nothing of this document
				*buffer = out[:0]
				buffers.Put(buffer)
			}()
			var failed DecodeError
			members(raw, func(_, part jsontext.Value) bool {
				v, e := item.read(part, "")
				if e != nil {
					// RT2: assemble path bottom-up in O(1) per level (never re-parse part!).
					failed = prependField(e, fmt.Sprintf("%s[%d]", field, len(out)))
					return false
				}
				out = append(out, v)
				return true
			})
			if failed != nil {
				return List[T]{}, failed
			}
			if len(out) == 0 {
				return List[T]{}, nil
			}
			return List[T]{Items: slices.Clone(out)}, nil
		},
	}
}

// OptionalSchema lets a field be absent.
func OptionalSchema[T any](inner Schema[T]) Schema[Option[T]] {
	return Schema[Option[T]]{
		optional: true,
		absent:   func(o Option[T]) bool { return !o.Some },
		make: func(g *gen) (Option[T], bool) {
			if g.r.IntN(3) == 0 {
				return None[T](), true
			}
			v, ok := inner.make(g)
			return Option[T]{v, ok}, true
		},
		write: func(b []byte, o Option[T]) []byte {
			if !o.Some {
				return append(b, "null"...)
			}
			return inner.write(b, o.Value)
		},
		read: func(raw jsontext.Value, field string) (Option[T], DecodeError) {
			if raw.Kind() == 'n' { // `none`, as it is written where it cannot be left out
				return None[T](), nil
			}
			v, e := inner.read(raw, field)
			if e != nil {
				return None[T](), e
			}
			return Some(v), nil
		},
	}
}

// Member is one field of an object schema.
type Member[R any] struct {
	name     string
	optional bool
	read     func(into *R, raw jsontext.Value, field string) DecodeError
	write    func(b []byte, from R) []byte
	absent   func(from R) bool // nil: the field is always written
	make     func(into *R, g *gen) bool
}

// Prop ties a JSON field to a record field.
func Prop[R, T any](name string, s Schema[T], get func(R) T, set func(*R, T)) Member[R] {
	var absent func(R) bool
	if s.absent != nil {
		absent = func(from R) bool { return s.absent(get(from)) }
	}
	return Member[R]{
		name:     name,
		absent:   absent,
		optional: s.optional,
		make: func(into *R, g *gen) bool {
			v, ok := s.make(g)
			if ok {
				set(into, v)
			}
			return ok
		},
		read: func(into *R, raw jsontext.Value, field string) DecodeError {
			v, e := s.read(raw, field)
			if e == nil {
				set(into, v)
			}
			return e
		},
		write: func(b []byte, from R) []byte { return s.write(b, get(from)) },
	}
}

// ObjectSchema decodes a record from its fields.
func ObjectSchema[R any](fields ...Member[R]) Schema[R] { return object("", false, fields) }

// TaggedSchema is the object schema of one case of a union.
func TaggedSchema[R any](fields ...Member[R]) Schema[R] { return object("tag", false, fields) }

// TaggedBy is TaggedSchema for a union told apart by another field.
func TaggedBy[R any](by string, fields ...Member[R]) Schema[R] { return object(by, false, fields) }

// TaggedByBare is TaggedBy where the telling field is written without quotes.
func TaggedByBare[R any](by string, fields ...Member[R]) Schema[R] { return object(by, true, fields) }

// TupleSchema reads a JSON array with exactly one element for each part, in order.
func TupleSchema[R any](parts ...Member[R]) Schema[R] {
	return Schema[R]{
		write: func(b []byte, r R) []byte {
			b = append(b, '[')
			for i, m := range parts {
				if i > 0 {
					b = append(b, ',')
				}
				b = m.write(b, r)
			}
			return append(b, ']')
		},
		make: func(g *gen) (R, bool) {
			var r R
			for _, m := range parts {
				if !m.make(&r, g) {
					return r, false
				}
			}
			return r, true
		},
		read: func(raw jsontext.Value, field string) (R, DecodeError) {
			var r R
			if raw.Kind() != '[' {
				return r, WrongType{field}
			}
			var failed DecodeError
			at := 0
			members(raw, func(_, part jsontext.Value) bool {
				if at < len(parts) {
					failed = parts[at].read(&r, part, field)
				}
				at++
				return failed == nil && at <= len(parts)
			})
			if failed == nil && at != len(parts) {
				failed = WrongType{field}
			}
			return r, failed
		},
	}
}

// within is the path of a field of the value at a path.
func within(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}

// twice is the path of the name an object holds two of.
func twice(raw jsontext.Value) string {
	_, err := jsontext.NewDecoder(bytes.NewReader(raw)).ReadValue()
	var found *jsontext.SyntacticError
	if !errors.As(err, &found) {
		return ""
	}
	path := ""
	for token := range found.JSONPointer.Tokens() {
		if n, err := strconv.Atoi(token); err == nil {
			path += "[" + strconv.Itoa(n) + "]"
		} else {
			path = within(path, token)
		}
	}
	return path
}

// object rejects unknown, repeated and missing keys.
func object[R any](by string, bare bool, fields []Member[R]) Schema[R] {
	written := func(b []byte, tag string) []byte { // the telling field's value
		if bare {
			return append(b, tag...)
		}
		return appendText(b, tag)
	}
	// written with names in order, so equal values give equal text
	sorted := slices.Clone(fields)
	slices.SortFunc(sorted, func(a, b Member[R]) int { return strings.Compare(a.name, b.name) })
	names := make([][]byte, len(sorted))
	for i, m := range sorted {
		names[i] = append(appendText(nil, m.name), ':')
	}
	// write appends the object, with the case's tag in its place among the names if it has one
	write := func(b []byte, r R, tag string) []byte {
		b = append(b, '{')
		first, pending := true, tag != ""
		next := func() {
			if !first {
				b = append(b, ',')
			}
			first = false
		}
		for i, m := range sorted {
			if pending && by < m.name {
				next()
				b, pending = written(append(appendText(b, by), ':'), tag), false
			}
			if m.absent != nil && m.absent(r) {
				continue
			}
			next()
			b = m.write(append(b, names[i]...), r)
		}
		if pending {
			next()
			b = written(append(appendText(b, by), ':'), tag)
		}
		return append(b, '}')
	}
	return Schema[R]{
		write:  func(b []byte, r R) []byte { return write(b, r, "") },
		tagged: write,
		make: func(g *gen) (R, bool) {
			var r R
			for _, m := range fields {
				if !m.make(&r, g) {
					return r, false
				}
			}
			return r, true
		},
		read: func(raw jsontext.Value, field string) (R, DecodeError) {
			var r R
			if raw.Kind() != '{' {
				return r, WrongType{field}
			}
			var failed DecodeError
			var few [1]uint64 // a bit a field, by position; no allocation up to 64 of them
			seen := few[:]
			if len(fields) > 64 {
				seen = make([]uint64, (len(fields)+63)/64)
			}
			unknown := ""
			members(raw, func(name, part jsontext.Value) bool {
				for i := range fields {
					if quoted(name, fields[i].name) {
						seen[i>>6] |= 1 << (i & 63)
						// RT2: parse child once with "" and prepend path bottom-up on error (O(D), zero re-parses!).
						if e := fields[i].read(&r, part, ""); e != nil {
							failed = prependField(e, within(field, fields[i].name))
							return false
						}
						return true
					}
				}
				if unknown == "" && !(by != "" && quoted(name, by)) {
					decoded, _ := jsontext.AppendUnquote(nil, name)
					unknown = string(decoded)
				}
				return true
			})
			if failed != nil {
				return r, failed
			}
			for i := range fields {
				if seen[i>>6]&(1<<(i&63)) == 0 && !fields[i].optional {
					return r, Missing{within(field, fields[i].name)}
				}
			}
			if unknown != "" {
				return r, Unexpected{within(field, unknown)}
			}
			return r, nil
		},
	}
}

var decoders = sync.Pool{New: func() any { return new(reader) }}

// reader is a decoder and the buffer it reads from, reused together.
type reader struct {
	d    jsontext.Decoder
	from bytes.Buffer
}

// members visits the elements of an array, or the names and values of an object, of a
// document already known to be valid. Nothing is copied: each value is a part of raw.
func members(raw jsontext.Value, visit func(name, value jsontext.Value) bool) {
	r := decoders.Get().(*reader)
	defer func() {
		r.from = bytes.Buffer{} // hold on to nothing of the document
		decoders.Put(r)
	}()
	r.from = *bytes.NewBuffer(raw)
	d := &r.d
	d.Reset(&r.from, jsontext.AllowDuplicateNames(true)) // checked once, over the whole document
	open, err := d.ReadToken()
	if err != nil {
		return
	}
	object := open.Kind() == '{'
	for k := d.PeekKind(); k != ']' && k != '}' && k != 0; k = d.PeekKind() {
		var name jsontext.Value
		if object {
			start := d.InputOffset()
			if err := d.SkipValue(); err != nil {
				return
			}
			name = trimmed(raw[start:d.InputOffset()])
		}
		value, err := d.ReadValue()
		if err != nil || !visit(name, value) {
			return
		}
	}
}

// trimmed drops the separator and space before a member name.
func trimmed(b []byte) jsontext.Value {
	for len(b) > 0 && b[0] != '"' {
		b = b[1:]
	}
	return b
}

// quoted reports that a member name, as written, spells name.
func quoted(written jsontext.Value, name string) bool {
	// RT16: check for backslash escapes BEFORE the fast slice comparison so `"a\n"` (decoded
	// as a+LF) never falsely matches a field literally named `a\n`!
	if bytes.IndexByte(written, '\\') < 0 {
		return len(written) == len(name)+2 && string(written[1:len(written)-1]) == name
	}
	decoded, err := jsontext.AppendUnquote(nil, written)
	return err == nil && string(decoded) == name
}
