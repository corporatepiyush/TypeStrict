package main

import (
	"unicode/utf16"
	"unicode/utf8"
)

// toUnits is text as the checker counts it, in UTF-16 code units, with no slice of runes between.
func toUnits(s string) []uint16 {
	out := make([]uint16, 0, len(s)) // never more units than bytes
	for _, r := range s {
		out = utf16.AppendRune(out, r)
	}
	return out
}

// fromUnits is code units as text, written straight into bytes sized once.
func fromUnits(units []uint16) string {
	return string(appendUnits(make([]byte, 0, len(units)), units))
}

// appendUnits writes code units as UTF-8: plain ASCII, nearly all of a source, byte by byte.
func appendUnits(out []byte, units []uint16) []byte {
	for i := 0; i < len(units); i++ {
		if units[i] < utf8.RuneSelf {
			out = append(out, byte(units[i]))
			continue
		}
		r := rune(units[i])
		if utf16.IsSurrogate(r) {
			r = utf8.RuneError
			if i+1 < len(units) {
				if pair := utf16.DecodeRune(rune(units[i]), rune(units[i+1])); pair != utf8.RuneError {
					r, i = pair, i+1
				}
			}
		}
		out = utf8.AppendRune(out, r)
	}
	return out
}
