package main

// Go's own fuzzing: coverage-guided, on every processor. Run one with
//   go test ./compiler -run xxx -fuzz FuzzLexer -fuzztime 60s

import (
	"math/rand/v2"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

// Rules chosen by a seed, on any text: the built table reads it as Go's own longest match does.
func FuzzLexer(f *testing.F) {
	for _, text := range []string{"", "abc", "aaab", "é\nA", "cab cab", "\xff\xfe"} {
		f.Add(uint64(1), text)
		f.Add(uint64(99), text)
	}
	f.Fuzz(func(t *testing.T, seed uint64, text string) {
		if len(text) > 200 {
			return
		}
		r := rand.New(rand.NewPCG(seed, seed))
		var patterns []string
		for range 1 + r.IntN(4) {
			patterns = append(patterns, random(r, 0))
		}
		lexer, ok := lexerOf(t, patterns)
		if !ok {
			return
		}
		got := lexer.Tokens(text)
		if !utf8.ValidString(text) {
			return // it must not fail on such text; what it reads of it is not compared
		}
		want, wantOK := reference(patterns, text)
		var have []string
		if !got.IsErr {
			for _, l := range got.Value.Items {
				have = append(have, l.Kind+":"+l.Text)
			}
		}
		if wantOK == got.IsErr || wantOK && strings.Join(have, "|") != strings.Join(want, "|") {
			t.Fatalf("rules %q on %q: got %v (failed: %v), want %v (ok: %v)", patterns, text, have, got.IsErr, want, wantOK)
		}
	})
}

// The rewriting before the checker reads a file changes no length, only `yield ` and
// `Do(function`, and nothing inside a string or a comment.
func FuzzBlockForms(f *testing.F) {
	for _, s := range []string{"yield* x", `"yield* x"`, "// Do(function\nDo(function* () {})", "`a ${yield* b} yield `", "Do (\n function", "/* yield */ x.Do(function)", "'Do(function'"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, source string) {
		out := underscored(source)
		if len(out) != len(source) {
			t.Fatalf("length changed: %q -> %q", source, out)
		}
		for i := range len(out) {
			if out[i] != source[i] && out[i] != '*' && out[i] != '_' {
				t.Fatalf("an unexpected change at %d: %q -> %q", i, source, out)
			}
		}
		// what stands alone in quotes stays as written
		if quoted := `"` + strings.Map(func(r rune) rune {
			if r == '"' || r == '\\' || r == '\n' || r == '\r' {
				return 'q'
			}
			return r
		}, source) + `"`; utf8.ValidString(source) && underscored(quoted) != quoted {
			t.Fatalf("a string was changed: %q -> %q", quoted, underscored(quoted))
		}
	})
}

// Whatever is written in `regex(...)`, it is read or refused, and what is read compiles with
// a group for every field.
func FuzzRegex(f *testing.F) {
	for _, s := range []string{`(?<a>\d+)-(?<b>\w*)`, `(?<a>x)+`, `((?<a>a)|(?<b>b))?`, `(?i)(?<é>.)`, `(`, `\1`, `(?<a__b>x)`, `(?<a>-?\d{2,5})`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, pattern string) {
		groups, wrong := readRegex(pattern)
		if wrong != "" {
			return
		}
		re, err := regexp.Compile(`\A(?:` + pattern + `)\z`)
		if err != nil {
			t.Fatalf("accepted %q, which does not compile: %v", pattern, err)
		}
		for _, g := range groups {
			if g.cap > re.NumSubexp() || re.SubexpNames()[g.cap] != g.name {
				t.Fatalf("%q: group %q is not number %d", pattern, g.name, g.cap)
			}
		}
	})
}
