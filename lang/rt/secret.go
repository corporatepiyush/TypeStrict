package rt

import (
	"crypto/subtle"
	"encoding/json/jsontext"
)

// Secret keeps a value out of anything that formats it.
type Secret[T any] struct{ value T }

// NewSecret wraps a value that must not be printed.
func NewSecret[T any](v T) Secret[T] { return Secret[T]{v} }

// A secret prints as a placeholder however it is formatted.
func (Secret[T]) String() string   { return "[secret]" }
func (Secret[T]) GoString() string { return "[secret]" }

// Reveal takes the value out, with a reason visible in the source.
func (s Secret[T]) Reveal(string) T { return s.value }

// Matches compares in constant time, so timing tells an attacker nothing.
// RT6: supports BOTH `Secret[string]` and `Secret[Bytes]` (previously only `string`).
func (s Secret[T]) Matches(guess T) bool {
	switch a := any(s.value).(type) {
	case string:
		b, ok := any(guess).(string)
		return ok && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
	case Bytes:
		b, ok := any(guess).(Bytes)
		return ok && subtle.ConstantTimeCompare([]byte(a.s), []byte(b.s)) == 1
	}
	return false
}

// Map transforms a secret without revealing it.
func (s Secret[T]) Map[U any](f func(T) U) Secret[U] { return Secret[U]{f(s.value)} }

// sealedSecret marks what no comparison may look into.
func (Secret[T]) sealedSecret() {}

// SecretSchema decodes a secret field.
func SecretSchema(inner Schema[string]) Schema[Secret[string]] {
	return Schema[Secret[string]]{
		make: func(g *gen) (Secret[string], bool) {
			v, ok := inner.make(g)
			return Secret[string]{v}, ok
		},
		read: func(raw jsontext.Value, field string) (Secret[string], DecodeError) {
			v, err := inner.read(raw, field)
			return Secret[string]{v}, err
		},
		write: func(b []byte, _ Secret[string]) []byte { return inner.write(b, "[secret]") },
	}
}
