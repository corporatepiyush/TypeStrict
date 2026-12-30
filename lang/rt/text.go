package rt

import (
	"strings"
	"unicode/utf8"
)

// Text helpers passed through to Go's library.
func Lower(s string) string          { return strings.ToLower(s) }
func EndsWith(s, suffix string) bool { return strings.HasSuffix(s, suffix) }

// IndexOf counts in characters, as `length` does.
func IndexOf(s, part string) Option[Int] {
	before, _, ok := strings.Cut(s, part)
	if !ok {
		return None[Int]()
	}
	return Some(Int(utf8.RuneCountInString(before)))
}

// Slice is by characters, and shares the text it is cut from.
// Keeps the common 1-char ASCII prefix check inlineable (e.g. radix trie edge dispatch)
// while delegating general multi-character / UTF-8 slicing to sliceSlow.
func Slice(s string, from, to Int) string {
	if from == 0 && to == 1 && len(s) > 0 && s[0] < utf8.RuneSelf {
		return s[:1]
	}
	return sliceSlow(s, from, to)
}

func sliceSlow(s string, from, to Int) string {
	from = max(0, from)
	if to <= from {
		return ""
	}
	// where everything up to the end of the cut is one byte a character, positions are bytes
	if end := int(min(to, Int(len(s)))); oneByteEach(s[:end]) {
		return s[min(int(min(from, Int(len(s)))), end):end]
	}
	start, count := len(s), Int(0)
	for i := range s {
		if count == from {
			start = i
		}
		if count == to {
			return s[start:i]
		}
		count++
	}
	return s[start:]
}

// oneByteEach reports text with no byte of a longer character, read eight bytes at a time.
func oneByteEach(s string) bool {
	i := 0
	for ; i+8 <= len(s); i += 8 {
		w := s[i : i+8]
		if (w[0]|w[1]|w[2]|w[3]|w[4]|w[5]|w[6]|w[7])&utf8.RuneSelf != 0 {
			return false
		}
	}
	for ; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}
