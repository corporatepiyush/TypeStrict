package main

import (
	"math/rand/v2"
	"regexp"
	"strings"
	"testing"
	"time"

	"lang/rt"
)

// random is an expression over a small alphabet, one letter of it outside ASCII.
func random(r *rand.Rand, depth int) string {
	atoms := []string{"a", "b", "c", "é", "[ab]", "[^a]", ".", `\n`, "(?i:a)", "[b-é]"}
	if depth > 2 {
		return atoms[r.IntN(len(atoms))]
	}
	switch r.IntN(8) {
	case 0:
		return random(r, depth+1) + random(r, depth+1)
	case 1:
		return "(?:" + random(r, depth+1) + "|" + random(r, depth+1) + ")"
	case 2:
		return "(?:" + random(r, depth+1) + ")*"
	case 3:
		return "(?:" + random(r, depth+1) + ")+"
	case 4:
		return "(?:" + random(r, depth+1) + ")?"
	case 5:
		return "(?:" + random(r, depth+1) + "){1,3}"
	}
	return atoms[r.IntN(len(atoms))]
}

// reference is maximal munch done the slow way, with Go's own longest match for each rule.
func reference(rules []string, text string) (tokens []string, ok bool) {
	var res []*regexp.Regexp
	for _, p := range rules {
		re := regexp.MustCompile(`\A(?:` + p + `)`)
		re.Longest()
		res = append(res, re)
	}
	for at := 0; at < len(text); {
		best, rule := 0, -1
		for i, re := range res {
			if m := re.FindStringIndex(text[at:]); m != nil && m[1] > best {
				best, rule = m[1], i
			}
		}
		if rule < 0 {
			return tokens, false
		}
		tokens = append(tokens, string(rune('0'+rule))+":"+text[at:at+best])
		at += best
	}
	return tokens, true
}

func lexerOf(t *testing.T, patterns []string) (rt.Lexer, bool) {
	table := newRxTable()
	var rules []*rx
	var kinds []string
	for i, p := range patterns {
		r, err := table.compile(p)
		if err != nil {
			t.Fatalf("%q: %v", p, err)
		}
		if r.nullable {
			return rt.Lexer{}, false
		}
		rules, kinds = append(rules, r), append(kinds, string(rune('0'+i)))
	}
	a, err := table.build(rules)
	if err != nil {
		return rt.Lexer{}, false
	}
	return rt.NewLexer(a.bounds, a.next, a.accept, kinds, make([]bool, len(rules))), true
}

func TestLexerAgainstRegexp(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	alphabet := []string{"a", "b", "c", "é", "A", "\n", "z"}
	tried := 0
	for tried < 4000 {
		var patterns []string
		for range 1 + r.IntN(4) {
			patterns = append(patterns, random(r, 0))
		}
		lexer, ok := lexerOf(t, patterns)
		if !ok {
			continue
		}
		tried++
		for range 40 {
			var b strings.Builder
			for range r.IntN(12) {
				b.WriteString(alphabet[r.IntN(len(alphabet))])
			}
			text := b.String()
			want, wantOK := reference(patterns, text)
			got := lexer.Tokens(text)
			var have []string
			if !got.IsErr {
				for _, l := range got.Value.Items {
					have = append(have, l.Kind+":"+l.Text)
				}
			}
			if wantOK == got.IsErr || wantOK && strings.Join(have, "|") != strings.Join(want, "|") {
				t.Fatalf("rules %q on %q: got %v (failed: %v), want %v (ok: %v)", patterns, text, have, got.IsErr, want, wantOK)
			}
		}
	}
}

// Rules `a` and `a*b` make naive maximal munch read the rest of the text at every token.
func TestLexerIsLinear(t *testing.T) {
	lexer, _ := lexerOf(t, []string{"a", "a*b"})
	start := time.Now()
	got := lexer.Tokens(strings.Repeat("a", 200_000))
	if got.IsErr || len(got.Value.Items) != 200_000 {
		t.Fatal("wrong tokens")
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Fatalf("200,000 tokens took %v: the scan is not linear", took)
	}
}
