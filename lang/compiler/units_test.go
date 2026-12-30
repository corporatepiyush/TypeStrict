package main

import (
	"slices"
	"testing"
	"unicode/utf16"
)

// The conversions say what the standard library says, without the slice of runes between: ASCII,
// wider characters, pairs, and bytes and units that are not well formed.
func TestUnits(t *testing.T) {
	for _, s := range []string{"", "let x = 1;\n", "é € 𝔘 😀 end", "bad \xff byte", "a\U0010FFFFb"} {
		want := utf16.Encode([]rune(s))
		if got := toUnits(s); !slices.Equal(got, want) {
			t.Errorf("toUnits(%q) = %v, want %v", s, got, want)
		}
		if got := fromUnits(want); got != string(utf16.Decode(want)) {
			t.Errorf("fromUnits(%v) = %q", want, got)
		}
	}
	for _, units := range [][]uint16{{0xD800}, {0xDC00, 'a'}, {'a', 0xD800, 'b'}, {0xD800, 0xD800, 0xDC00}} {
		if got := fromUnits(units); got != string(utf16.Decode(units)) {
			t.Errorf("fromUnits(%v) = %q, want %q", units, got, string(utf16.Decode(units)))
		}
	}
}
