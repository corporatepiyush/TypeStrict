package rt

import (
	"math"
	"sort"
	"strconv"
	"unicode/utf8"
)

// Lexeme is one token: what kind of rule matched, the text, and where it begins.
type Lexeme struct {
	Kind, Text       string
	At, Line, Column Int // `At` in characters from 0; line and column from 1
}

// ParseError says where reading stopped, what could have stood there, and what did.
type ParseError struct {
	Line, Column Int
	Expected     List[string]
	Found        string
}

// Lexer runs the automaton the compiler built from the rules.
type Lexer struct{ t *lexTable }

// lexTable is the automaton built at compile time.
type lexTable struct {
	bounds []rune
	ascii  [utf8.RuneSelf]int32
	next   []int32
	accept []int16
	kinds  []string
	skip   []bool
}

// NewLexer wraps the generated tables.
func NewLexer(bounds []rune, next []int32, accept []int16, kinds []string, skip []bool) Lexer {
	t := &lexTable{bounds: bounds, next: next, accept: accept, kinds: kinds, skip: skip}
	for c := range t.ascii {
		t.ascii[c] = t.search(rune(c))
	}
	return Lexer{t}
}

// search finds the character class of a rune.
func (t *lexTable) search(c rune) int32 {
	return int32(sort.Search(len(t.bounds), func(i int) bool { return t.bounds[i] > c }) - 1)
}

// scan calls emit for each token in turn. The longest match wins, and of rules matching as
// much, the first. Where a scan ran past its last match and found no other, the states it
// passed through are remembered, so that no later scan walks them again (Reps, 1998): the
// whole text is read in time linear in its length.
func (t *lexTable) scan(text string, emit func(rule int, from, to int)) (stopped int, ok bool) {
	if len(t.accept) == 0 || len(t.bounds) == 0 {
		return 0, len(text) == 0
	}
	classes := len(t.bounds)
	var failed map[uint64]bool
	var trail []uint64
	for from := 0; from < len(text); {
		state, rule, end := int32(0), -1, from
		trail = trail[:0]
		for at := from; at < len(text); {
			var class int32
			size := 1
			if b := text[at]; b < utf8.RuneSelf {
				class = t.ascii[b]
			} else {
				var c rune
				c, size = utf8.DecodeRuneInString(text[at:])
				class = t.search(c)
			}
			if state = t.next[int(state)*classes+int(class)]; state < 0 {
				break
			}
			at += size
			if accepted := t.accept[state]; accepted >= 0 {
				rule, end = int(accepted), at
				trail = trail[:0]
				continue
			}
			key := uint64(state)<<40 | uint64(at)
			if failed[key] {
				break
			}
			trail = append(trail, key)
		}
		if len(trail) > 0 {
			if failed == nil {
				failed = map[uint64]bool{}
			}
			for _, key := range trail {
				failed[key] = true
			}
		}
		if rule < 0 {
			return from, false
		}
		emit(rule, from, end)
		from = end
	}
	return len(text), true
}

// position counts lines and characters forward through a text.
type position struct {
	byte_, at, line, column int
}

// advance tracks byte offset, character index, line, and column for lexemes and errors.
// An ASCII fast path avoids utf8.DecodeRuneInString overhead on every single ASCII byte.
func (p *position) advance(text string, to int) {
	i, at, line, col := p.byte_, p.at, p.line, p.column
	for i < to {
		b := text[i]
		if b < utf8.RuneSelf {
			i++
			at++
			if b == '\n' {
				line++
				col = 1
			} else {
				col++
			}
			continue
		}
		_, size := utf8.DecodeRuneInString(text[i:])
		i += size
		at++
		col++
	}
	p.byte_, p.at, p.line, p.column = i, at, line, col
}

// scanned is one token as scanned: the rule, and where it lies. A Lexeme, with its text and its
// line and column, is made only where one is wanted.
type scanned struct{ rule, from, to int32 }

// read scans the whole text directly into a pooled []scanned slice, leaving out skipped
// rules. Inlining the DFA loop here avoids a per-token closure callback and lazily avoids
// allocating the Reps memo table unless a non-accepting suffix actually backtracks.
func (l Lexer) read(text string) ([]scanned, *ParseError) {
	if len(text) > math.MaxInt32 {
		Trap("a text to be read holds at most 2,147,483,647 bytes")
	}
	// Pre-size from text length (up to 1M tokens, well within tokenScratch's 4M cap) so
	// large JSON/XML/source inputs avoid repeated slice doublings during lexing.
	est := min(max(len(text)/3, 64), 1<<20)
	out := tokenScratch.get(est)[:0]

	t := l.t
	classes := len(t.bounds)
	ascii := &t.ascii
	next := t.next
	accept := t.accept
	skip := t.skip
	n := len(text)

	var failed map[uint64]bool
	var trail []uint64
	for from := 0; from < n; {
		state, rule, end := int32(0), int32(-1), from
		trail = trail[:0]
		for at := from; at < n; {
			var class int32
			size := 1
			if b := text[at]; b < utf8.RuneSelf {
				class = ascii[b]
			} else {
				var c rune
				c, size = utf8.DecodeRuneInString(text[at:])
				class = t.search(c)
			}
			state = next[int(state)*classes+int(class)]
			if state < 0 {
				break
			}
			at += size
			if accepted := accept[state]; accepted >= 0 {
				rule, end = int32(accepted), at
				if len(trail) > 0 {
					trail = trail[:0]
				}
				continue
			}
			key := uint64(state)<<40 | uint64(at)
			if failed != nil && failed[key] {
				break
			}
			trail = append(trail, key)
		}
		if len(trail) > 0 {
			if failed == nil {
				failed = map[uint64]bool{}
			}
			for _, key := range trail {
				failed[key] = true
			}
		}
		if rule < 0 {
			tokenScratch.put(out)
			p := position{line: 1, column: 1}
			p.advance(text, from)
			c, _ := utf8.DecodeRuneInString(text[from:])
			return nil, &ParseError{Int(p.line), Int(p.column), ListOf("a token"), strconv.QuoteRune(c)}
		}
		if !skip[rule] {
			out = append(out, scanned{rule, int32(from), int32(end)})
		}
		from = end
	}
	return out, nil
}

// lexeme makes the Lexeme of a token. Tokens are asked for in order, so the position only
// moves forward.
func (l Lexer) lexeme(text string, t scanned, p *position) Lexeme {
	p.advance(text, int(t.from))
	return Lexeme{l.t.kinds[t.rule], text[t.from:t.to], Int(p.at), Int(p.line), Int(p.column)}
}

// Tokens reads the whole text into Lexemes.
func (l Lexer) Tokens(text string) Result[List[Lexeme]] {
	read, failed := l.read(text)
	if failed != nil {
		return Err[List[Lexeme]](*failed)
	}
	out := make([]Lexeme, len(read))
	p := position{line: 1, column: 1}
	for i, t := range read {
		out[i] = l.lexeme(text, t, &p)
	}
	tokenScratch.put(read)
	return Ok(ListOf(out...))
}
