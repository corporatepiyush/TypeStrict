// Grammars over a lexer's tokens. The compiler has checked that each has one reading of every
// input with one token of lookahead, so a parser never goes back: at a choice it looks at the
// next token and takes the only branch that can start with it.
package rt

import (
	"slices"
	"strconv"
	"sync"
)

// kindSet is a set of token kinds, by their number in the lexer.
type kindSet []uint64

// has tests a token kind in a bit set.
func (b kindSet) has(k int) bool { return k >= 0 && k>>6 < len(b) && b[k>>6]&(1<<(k&63)) != 0 }

// union merges two bit sets.
func union(a, b kindSet) kindSet {
	if len(a) < len(b) {
		a, b = b, a
	}
	out := a
	for i, w := range b {
		if out[i]|w != out[i] {
			if &out[0] == &a[0] {
				out = slices.Clone(a)
			}
			out[i] |= w
		}
	}
	return out
}

const (
	shapeToken = iota
	shapeAlways
	shapeSame // a map, or a use of a recursive grammar
	shapeSequence
	shapeChoice
	shapeMany
)

// shape is what a grammar can begin with and whether it can be empty: all a parser needs to
// choose. It is made when the grammar is, and does not change afterwards.
type shape struct {
	op          uint8
	kids        []*shape
	null        bool
	first       kindSet
	firstMask   uint64 // fast single-word bitmask when len(first) == 1 (all rules < 64)
	tokenKind   int    // for shapeToken: exact rule index (>= 0); -1 otherwise
	lexer       *lexTable
	prepare     func()    // optional one-time initialization (e.g. Choice dispatch table)
	prepareOnce sync.Once // guarantees prepare runs at most once safely across goroutines
	graphOnce   sync.Once // guarantees prepareAll walks the reachable grammar graph once per root
}

// prepareAll runs every Choice dispatch-table initializer reachable from s exactly once
// before parsing begins, eliminating per-token sync.Once atomic loads inside Choice.run.
func (s *shape) prepareAll() {
	s.graphOnce.Do(func() {
		seen := map[*shape]bool{}
		var walk func(n *shape)
		walk = func(n *shape) {
			if n == nil || seen[n] {
				return
			}
			seen[n] = true
			for _, k := range n.kids {
				walk(k)
			}
			if n.prepare != nil {
				n.prepareOnce.Do(n.prepare)
			}
		}
		walk(s)
	})
}

// hasFirst tests whether token kind k is in s.first, using a 1-instruction bit test
// for grammars with <= 64 token kinds.
func (s *shape) hasFirst(k int) bool {
	if uint(k) < 64 && len(s.first) <= 1 {
		return s.firstMask&(1<<uint(k)) != 0
	}
	return s.first.has(k)
}

// settle recomputes a shape from its parts, and reports whether it changed. It writes only
// what differs: grammars already settled may be shared between tasks.
func (s *shape) settle() bool {
	null, first, lexer := s.null, s.first, s.lexer
	switch s.op {
	case shapeToken:
		if len(s.first) == 1 {
			s.firstMask = s.first[0]
		}
		return false
	case shapeAlways:
		null = true
	case shapeSame:
		if len(s.kids) == 1 {
			null, first, lexer = s.kids[0].null, s.kids[0].first, s.kids[0].lexer
		}
	case shapeMany:
		null, first, lexer = true, s.kids[0].first, s.kids[0].lexer
	case shapeSequence:
		null, first = true, nil
		for _, k := range s.kids {
			if null {
				first = union(first, k.first)
			}
			null = null && k.null
		}
	case shapeChoice:
		null, first = false, nil
		for _, k := range s.kids {
			null, first = null || k.null, union(first, k.first)
		}
	}
	for _, k := range s.kids {
		if lexer == nil {
			lexer = k.lexer
		}
	}
	var mask uint64
	if len(first) == 1 {
		mask = first[0]
	}
	if null == s.null && slices.Equal(first, s.first) && mask == s.firstMask && lexer == s.lexer {
		return false
	}
	s.null, s.first, s.firstMask, s.lexer = null, first, mask, lexer
	return true
}

// shaped describes a parser's structure, from which its first tokens are computed.
func shaped(op uint8, kids ...*shape) *shape {
	s := &shape{op: op, kids: kids, tokenKind: -1}
	s.settle()
	return s
}

// parser is the state of one parse: tokens, position and what was expected.
type parser struct {
	text          string
	lexer         Lexer
	tokens        []scanned
	where         position
	at, depth     int
	expected      kindSet
	expectedAt    int
	trackExpected bool // false on the fast path; enabled on cold error re-parse
	tooDeep       bool
}

// next is the kind of the token not yet taken: the number of its rule.
func (p *parser) next() int {
	if p.at < len(p.tokens) {
		return int(p.tokens[p.at].rule)
	}
	return -1
}

// expect notes what could have stood here, for the message if nothing does.
// Skipped on the happy path (trackExpected == false) so valid parses never allocate kindSets.
func (p *parser) expect(of kindSet) {
	if !p.trackExpected {
		return
	}
	if p.expectedAt != p.at {
		p.expected, p.expectedAt = nil, p.at
	}
	p.expected = union(p.expected, of)
}

// Grammar reads tokens into an A.
type Grammar[A any] struct {
	s   *shape
	run func(*parser) (A, bool)
}

// Token is one token of a kind.
func (l Lexer) Token(kind string) Grammar[Lexeme] {
	s, k, set := l.tokenShape(kind)
	return Grammar[Lexeme]{s, func(p *parser) (Lexeme, bool) {
		if p.next() == k {
			tok := p.tokens[p.at]
			p.at++
			return p.lexer.lexeme(p.text, tok, &p.where), true
		}
		p.expect(set)
		return Lexeme{}, false
	}}
}

// tokenShape constructs the static LL(1) shape for a single token kind.
func (l Lexer) tokenShape(kind string) (*shape, int, kindSet) {
	k := slices.Index(l.t.kinds, kind)
	if k < 0 {
		Trap("unknown token kind `" + kind + "`")
	}
	set := make(kindSet, k/64+1)
	set[k/64] = 1 << (k % 64)
	var mask uint64
	if len(set) == 1 {
		mask = set[0]
	}
	return &shape{op: shapeToken, first: set, firstMask: mask, tokenKind: k, lexer: l.t}, k, set
}

// TokenMapText matches one token of kind and applies f directly to its slice of the input
// text, skipping position tracking (`p.where.advance`) and Lexeme construction.
// Stage 2 rewrites `L.Token(k).Map(func(t Lexeme) B { ... t.Text ... })` when t's At/Line/
// Column/Kind fields are never read. Error reporting re-scans positions from scratch, and any
// other rule that DOES read a full Lexeme still advances `p.where` cleanly to its offset.
func TokenMapText[B any](l Lexer, kind string, f func(string) B) Grammar[B] {
	tokShape, k, set := l.tokenShape(kind)
	return Grammar[B]{shaped(shapeSame, tokShape), func(p *parser) (B, bool) {
		if p.next() == k {
			tok := p.tokens[p.at]
			p.at++
			return f(p.text[tok.from:tok.to]), true
		}
		p.expect(set)
		var none B
		return none, false
	}}
}

// TokenConst matches one token of kind and returns a precomputed constant value v without
// invoking a mapping closure or advancing line/column counters.
func TokenConst[B any](l Lexer, kind string, v B) Grammar[B] {
	tokShape, k, set := l.tokenShape(kind)
	return Grammar[B]{shaped(shapeSame, tokShape), func(p *parser) (B, bool) {
		if p.next() == k {
			p.at++
			return v, true
		}
		p.expect(set)
		var none B
		return none, false
	}}
}

// TokenMapDiscard matches one token of kind and calls f() when the Lexeme is ignored.
func TokenMapDiscard[B any](l Lexer, kind string, f func() B) Grammar[B] {
	tokShape, k, set := l.tokenShape(kind)
	return Grammar[B]{shaped(shapeSame, tokShape), func(p *parser) (B, bool) {
		if p.next() == k {
			p.at++
			return f(), true
		}
		p.expect(set)
		var none B
		return none, false
	}}
}

// TokenTextThenSkip matches kind followed immediately by skipKind (whose Lexeme is discarded)
// and applies f directly to the first token's text in one flat closure (e.g. JSON `"key":`).
func TokenTextThenSkip[B any](l Lexer, kind, skipKind string, f func(string) B) Grammar[B] {
	s1, k1, set1 := l.tokenShape(kind)
	s2, k2, set2 := l.tokenShape(skipKind)
	return Grammar[B]{shaped(shapeSequence, s1, s2), func(p *parser) (B, bool) {
		var none B
		if p.next() != k1 {
			p.expect(set1)
			return none, false
		}
		tok := p.tokens[p.at]
		p.at++
		if p.next() != k2 {
			p.expect(set2)
			return none, false
		}
		p.at++
		return f(p.text[tok.from:tok.to]), true
	}}
}

// ThenSkipToken matches g followed by a discarded token of skipKind, calling f on g's value.
func ThenSkipToken[A, B any](g Grammar[A], l Lexer, skipKind string, f func(A) B) Grammar[B] {
	s2, k2, set2 := l.tokenShape(skipKind)
	return Grammar[B]{shaped(shapeSequence, g.s, s2), func(p *parser) (B, bool) {
		var none B
		a, ok := g.run(p)
		if !ok {
			return none, false
		}
		if p.next() != k2 {
			p.expect(set2)
			return none, false
		}
		p.at++
		return f(a), true
	}}
}

// Always reads nothing and gives v.
func Always[A any](v A) Grammar[A] {
	return Grammar[A]{shaped(shapeAlways), func(*parser) (A, bool) { return v, true }}
}

// Map transforms what a grammar reads.
func (g Grammar[A]) Map[B any](f func(A) B) Grammar[B] {
	return Grammar[B]{shaped(shapeSame, g.s), func(p *parser) (B, bool) {
		a, ok := g.run(p)
		if !ok {
			var none B
			return none, false
		}
		return f(a), true
	}}
}

// Then reads one grammar and the next.
func (g Grammar[A]) Then[B, C any](next Grammar[B], join func(A, B) C) Grammar[C] {
	return Grammar[C]{shaped(shapeSequence, g.s, next.s), func(p *parser) (C, bool) {
		var none C
		a, ok := g.run(p)
		if !ok {
			return none, false
		}
		b, ok := next.run(p)
		if !ok {
			return none, false
		}
		return join(a, b), true
	}}
}

// Choice picks the branch the next token allows, without backtracking.
// A dispatch table mapping token kind -> branch index is built once via shape.prepareAll
// at Grammar.Parse entry (after Recursive.settle completes), so hot Choice dispatch does
// O(1) array indexing with zero per-token sync.Once atomic loads.
func Choice[A any](each ...Grammar[A]) Grammar[A] {
	parts := make([]*shape, len(each))
	for i, g := range each {
		parts[i] = g.s
	}
	s := shaped(shapeChoice, parts...)
	var (
		table   []int16
		nullIdx int16 = -1
	)
	s.prepare = func() {
		nKinds := 0
		if s.lexer != nil {
			nKinds = len(s.lexer.kinds)
		}
		if nKinds > 0 {
			table = make([]int16, nKinds)
			for i := range table {
				table[i] = -1
			}
			for bi, g := range each {
				for k := range nKinds {
					if table[k] < 0 && g.s.first.has(k) {
						table[k] = int16(bi)
					}
				}
			}
		}
		for bi, g := range each {
			if g.s.null {
				nullIdx = int16(bi)
				break
			}
		}
	}
	return Grammar[A]{s, func(p *parser) (A, bool) {
		k := p.next()
		if uint(k) < uint(len(table)) {
			if bi := table[k]; bi >= 0 {
				return each[bi].run(p)
			}
		}
		if nullIdx >= 0 {
			p.expect(s.first)
			return each[nullIdx].run(p)
		}
		p.expect(s.first)
		var none A
		return none, false
	}}
}

// Optional reads a grammar if it starts here.
func Optional[A any](g Grammar[A]) Grammar[Option[A]] {
	return Choice(g.Map(Some[A]), Always(None[A]()))
}

// Many reads a grammar as long as it starts again.
func Many[A any](g Grammar[A]) Grammar[List[A]] {
	return Grammar[List[A]]{shaped(shapeMany, g.s), func(p *parser) (List[A], bool) {
		var out []A
		for g.s.hasFirst(p.next()) {
			v, ok := g.run(p)
			if !ok {
				return List[A]{}, false
			}
			out = append(out, v)
		}
		p.expect(g.s.first)
		return ListOf(out...), true
	}}
}

// Many1, SepBy1 and ChainLeft have the shape of the sequences they are, and read in one loop.
func Many1[A any](g Grammar[A]) Grammar[List[A]] {
	s := shaped(shapeSequence, g.s, shaped(shapeMany, g.s))
	return Grammar[List[A]]{s, func(p *parser) (List[A], bool) {
		first, ok := g.run(p)
		if !ok {
			return List[A]{}, false
		}
		out := make([]A, 1, 4)
		out[0] = first
		for g.s.hasFirst(p.next()) {
			v, ok := g.run(p)
			if !ok {
				return List[A]{}, false
			}
			out = append(out, v)
		}
		p.expect(g.s.first)
		return ListOf(out...), true
	}}
}

// SepBy1 reads one or more items between separators in one direct loop (no per-element closure).
// When separator is a plain Token, we match its rule index directly without building a discarded Lexeme.
func SepBy1[A, B any](item Grammar[A], separator Grammar[B]) Grammar[List[A]] {
	manyShape := shaped(shapeMany, shaped(shapeSequence, separator.s, item.s))
	s := shaped(shapeSequence, item.s, manyShape)
	sepTok := -1
	if separator.s.op == shapeToken {
		sepTok = separator.s.tokenKind
	}
	return Grammar[List[A]]{s, func(p *parser) (List[A], bool) {
		first, ok := item.run(p)
		if !ok {
			return List[A]{}, false
		}
		out := make([]A, 1, 4)
		out[0] = first
		if sepTok >= 0 {
			for p.next() == sepTok {
				p.at++
				v, ok := item.run(p)
				if !ok {
					return List[A]{}, false
				}
				out = append(out, v)
			}
			p.expect(manyShape.first)
			return ListOf(out...), true
		}
		for manyShape.hasFirst(p.next()) {
			if _, ok := separator.run(p); !ok {
				return List[A]{}, false
			}
			v, ok := item.run(p)
			if !ok {
				return List[A]{}, false
			}
			out = append(out, v)
		}
		p.expect(manyShape.first)
		return ListOf(out...), true
	}}
}

// SepBy reads zero or more items separated by separator directly in one loop without an
// intermediate Choice/Always wrapper closure.
func SepBy[A, B any](item Grammar[A], separator Grammar[B]) Grammar[List[A]] {
	manyShape := shaped(shapeMany, shaped(shapeSequence, separator.s, item.s))
	s1 := shaped(shapeSequence, item.s, manyShape)
	s := shaped(shapeChoice, s1, shaped(shapeAlways))
	sepTok := -1
	if separator.s.op == shapeToken {
		sepTok = separator.s.tokenKind
	}
	return Grammar[List[A]]{s, func(p *parser) (List[A], bool) {
		if !item.s.hasFirst(p.next()) {
			p.expect(s.first)
			return List[A]{}, true
		}
		first, ok := item.run(p)
		if !ok {
			return List[A]{}, false
		}
		out := make([]A, 1, 4)
		out[0] = first
		if sepTok >= 0 {
			for p.next() == sepTok {
				p.at++
				v, ok := item.run(p)
				if !ok {
					return List[A]{}, false
				}
				out = append(out, v)
			}
			p.expect(manyShape.first)
			return ListOf(out...), true
		}
		for manyShape.hasFirst(p.next()) {
			if _, ok := separator.run(p); !ok {
				return List[A]{}, false
			}
			v, ok := item.run(p)
			if !ok {
				return List[A]{}, false
			}
			out = append(out, v)
		}
		p.expect(manyShape.first)
		return ListOf(out...), true
	}}
}

// Enclosed is inner between two others, run in one direct closure without nested Then wrappers.
// Plain open/close Token delimiters skip Lexeme construction since their values are discarded.
func Enclosed[O, A, C any](open Grammar[O], inner Grammar[A], close Grammar[C]) Grammar[A] {
	s := shaped(shapeSequence, open.s, inner.s, close.s)
	openTok, closeTok := -1, -1
	if open.s.op == shapeToken {
		openTok = open.s.tokenKind
	}
	if close.s.op == shapeToken {
		closeTok = close.s.tokenKind
	}
	return Grammar[A]{s, func(p *parser) (A, bool) {
		var none A
		if openTok >= 0 {
			if p.next() != openTok {
				p.expect(open.s.first)
				return none, false
			}
			p.at++
		} else if _, ok := open.run(p); !ok {
			return none, false
		}
		a, ok := inner.run(p)
		if !ok {
			return none, false
		}
		if closeTok >= 0 {
			if p.next() != closeTok {
				p.expect(close.s.first)
				return none, false
			}
			p.at++
		} else if _, ok := close.run(p); !ok {
			return none, false
		}
		return a, true
	}}
}

// ChainLeft reads items joined by operators, grouped to the left.
func ChainLeft[A any](item Grammar[A], operator Grammar[func(A, A) A]) Grammar[A] {
	s := shaped(shapeSequence, item.s, shaped(shapeMany, shaped(shapeSequence, operator.s, item.s)))
	return Grammar[A]{s, func(p *parser) (A, bool) {
		total, ok := item.run(p)
		if !ok {
			return total, false
		}
		// what another turn can begin with: the operator, or the item where the operator
		// reads nothing
		turn := s.kids[1].first
		for turn.has(p.next()) {
			join, ok := operator.run(p)
			if !ok {
				return total, false
			}
			right, ok := item.run(p)
			if !ok {
				return total, false
			}
			total = join(total, right)
		}
		p.expect(turn)
		return total, true
	}}
}

// deepest is how far a recursive grammar may go into itself before the input is refused.
const deepest = 20000

// Recursive is the grammar that body makes of itself.
func Recursive[A any](body func(Grammar[A]) Grammar[A]) Grammar[A] {
	self := &shape{op: shapeSame}
	var made Grammar[A]
	use := func(p *parser) (A, bool) {
		if p.depth++; p.depth > deepest {
			p.tooDeep = true
			var none A
			return none, false
		}
		a, ok := made.run(p)
		p.depth--
		return a, ok
	}
	made = body(Grammar[A]{self, use})
	self.kids = []*shape{made.s}
	// what the grammar can start with depends on itself: settle until nothing changes
	for changed := true; changed; {
		changed = false
		seen := map[*shape]bool{}
		var visit func(s *shape)
		visit = func(s *shape) {
			if seen[s] {
				return
			}
			seen[s] = true
			for _, k := range s.kids {
				visit(k)
			}
			changed = s.settle() || changed
		}
		visit(self)
	}
	return Grammar[A]{self, use}
}

// Parse reads the whole text.
func (g Grammar[A]) Parse(text string) Result[A] {
	g.s.prepareAll()
	p := &parser{text: text, lexer: Lexer{g.s.lexer}, where: position{line: 1, column: 1}}
	var names []string
	if g.s.lexer == nil {
		if text != "" { // a grammar with no tokens reads nothing at all
			return Err[A](ParseError{1, 1, ListOf("end of input"), strconv.Quote(text)})
		}
	} else {
		names = g.s.lexer.kinds
		tokens, failed := p.lexer.read(text)
		if failed != nil {
			return Err[A](*failed)
		}
		p.tokens = tokens
		defer tokenScratch.put(tokens) // every lexeme handed out is a copy
	}
	value, ok := g.run(p)
	if ok && p.at == len(p.tokens) {
		return Ok(value)
	}
	// Cold error path: re-run over the already-scanned tokens with expected-set tracking
	// enabled so error diagnostics stay identical while valid parses do zero expect work.
	p2 := &parser{text: text, lexer: p.lexer, tokens: p.tokens, where: position{line: 1, column: 1}, trackExpected: true}
	_, ok = g.run(p2)
	p = p2
	var expected []string
	if p.expectedAt == p.at {
		for k, name := range names {
			if p.expected.has(k) {
				expected = append(expected, name)
			}
		}
	}
	if ok {
		expected = append(expected, "end of input")
	}
	failure := ParseError{Expected: ListOf(expected...), Found: "end of input"}
	where := position{line: 1, column: 1}
	if p.at < len(p.tokens) {
		t := p.tokens[p.at]
		where.advance(text, int(t.from))
		failure.Found = strconv.Quote(text[t.from:t.to])
	} else {
		where.advance(text, len(text))
	}
	failure.Line, failure.Column = Int(where.line), Int(where.column)
	if p.tooDeep {
		failure.Found = "input nested too deeply"
	}
	return Err[A](failure)
}
