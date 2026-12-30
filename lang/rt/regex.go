package rt

import (
	"regexp"
	"strconv"
)

// Regex is a pattern the compiler has checked, and the reading of its groups.
type Regex[T any] struct {
	whole, part *regexp.Regexp
	read        func(text string, at []int) (T, bool)
}

// NewRegex compiles a pattern the compiler already checked, with its typed group reader.
func NewRegex[T any](pattern string, read func(string, []int) (T, bool)) Regex[T] {
	return Regex[T]{regexp.MustCompile(`\A(?:` + pattern + `)\z`), regexp.MustCompile(pattern), read}
}

// match runs a pattern and reads the groups.
func (r Regex[T]) match(re *regexp.Regexp, text string) Option[T] {
	if at := re.FindStringSubmatchIndex(text); at != nil {
		if v, ok := r.read(text, at); ok {
			return Some(v)
		}
	}
	return None[T]()
}

// Parse reads the whole text; Find the first part of it that matches.
func (r Regex[T]) Parse(text string) Option[T] { return r.match(r.whole, text) }

// Find looks for the pattern anywhere in the text.
func (r Regex[T]) Find(text string) Option[T] { return r.match(r.part, text) }

// Number is a group of digits as an integer, if one holds it.
func Number(s string) (Int, bool) {
	v, err := strconv.ParseInt(s, 10, 64)
	return Int(v), err == nil
}
