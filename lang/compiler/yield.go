// The checker underneath is given each of the program's files a little changed, and the files
// on disk are never touched.
//
// A do-block is written `Do(function* () { ... })`; the checker is given `__(function`, the same
// length, whose type the compiler decides from the steps.
//
// A whole number, `3`, is an integer of whatever size its place asks for; the checker would
// take it for a floating-point one. It reads `__n(3)`, whose type it infers from the place,
// and the positions it reports are mapped back.
package main

import (
	"regexp"
	"slices"
	"sort"
	"strings"
)

// opensBlock reports `(function` after `Do`.
func opensBlock(rest string) bool {
	rest, ok := strings.CutPrefix(strings.TrimLeft(rest, " \t\r\n"), "(")
	return ok && strings.HasPrefix(strings.TrimLeft(rest, " \t\r\n"), "function")
}

// underscored rewrites each `Do(function` that is code, not part of a string or a comment, to
// `__(function`, leaving every position where it was.
func underscored(source string) string {
	if !strings.Contains(source, "Do") {
		return source
	}
	out := []byte(source)
	// templates holds, for each template literal we are inside of, how many braces are open
	// in the `${...}` being read.
	var templates []int
	word := func(c byte) bool {
		return c == '_' || c == '$' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
	}
	// text skips the literal part of a template, up to its end or the next `${`.
	text := func(i int) int {
		for ; i < len(source); i++ {
			switch {
			case source[i] == '\\':
				i++
			case source[i] == '`':
				templates = templates[:len(templates)-1]
				return i + 1
			case source[i] == '$' && i+1 < len(source) && source[i+1] == '{':
				return i + 2
			}
		}
		return i
	}
	for i := 0; i < len(source); {
		switch c := source[i]; {
		case strings.HasPrefix(source[i:], "//"):
			if end := strings.IndexByte(source[i:], '\n'); end >= 0 {
				i += end
			} else {
				i = len(source)
			}
		case strings.HasPrefix(source[i:], "/*"):
			if end := strings.Index(source[i+2:], "*/"); end >= 0 {
				i += end + 4
			} else {
				i = len(source)
			}
		case c == '"' || c == '\'':
			for i++; i < len(source) && source[i] != c && source[i] != '\n'; i++ {
				if source[i] == '\\' {
					i++
				}
			}
			i++
		case c == '`':
			templates = append(templates, 0)
			i = text(i + 1)
		case c == '{' && len(templates) > 0:
			templates[len(templates)-1]++
			i++
		case c == '}' && len(templates) > 0:
			if templates[len(templates)-1] == 0 {
				i = text(i + 1)
			} else {
				templates[len(templates)-1]--
				i++
			}
		case word(c):
			start := i
			for i < len(source) && word(source[i]) {
				i++
			}
			if source[start:i] == "Do" && (start == 0 || source[start-1] != '.') && opensBlock(source[i:]) {
				out[start], out[start+1] = '_', '_'
			}
		default:
			i++
		}
	}
	return string(out)
}

// shift maps positions in what the checker read back to positions in what was written. Both
// are counted in UTF-16 units.
type shift struct {
	at    []int       // where each piece was put, in the written text
	added []int       // how much had been put in before and including it
	base  *program    // what was written, for passing over space and comments
	blank map[int]int // where each operator that was blanked out begins and ends
}

// start is where a piece that begins at pos begins in what was written. A piece that the
// checker saw begin in the blanks of an operator begins after that operator.
func (s shift) start(pos int) int {
	pos = s.original(pos)
	for len(s.blank) > 0 {
		to, ok := s.blank[s.base.skipTrivia(pos)]
		if !ok {
			break
		}
		pos = to
	}
	return pos
}

// original maps a position in the rewritten source back to what the programmer wrote.
func (s shift) original(pos int) int {
	// the last piece that begins before pos, in the text the checker read
	before := func(i int) int {
		if i == 0 {
			return 0
		}
		return s.added[i-1]
	}
	i := sort.Search(len(s.at), func(i int) bool { return s.at[i]+before(i) >= pos }) - 1
	if i < 0 {
		return pos
	}
	if pos < s.at[i]+s.added[i] { // inside what was put there
		return s.at[i]
	}
	return pos - s.added[i]
}

// span is a stretch of source holding a number literal.
type span struct {
	from, to int
	plain    bool   // only ever an `Int`
	as       string // the numeric type the program wrote for it, where the checker cannot see it
}

// `__n` takes its type from its place; `__i`, of the same length, is an `Int`.
const literalOpen, plainOpen, literalClose = "__n(", "__i(", ")"

const constantOpen = "__c("

var arithmeticOps = map[int]bool{kPlus: true, kMinus: true, kStar: true, kSlash: true, kPercent: true}

// constants lists the sums and products of whole numbers that stand alone, `24 * 60`: each
// is the largest such expression, and none is one side of another operator.
func constantSums(root *node, source []uint16, skip func(int) int) (out []span) {
	var whole func(n *node) bool // made of whole numbers written plainly
	whole = func(n *node) bool {
		switch n = plain(n); {
		case n.kind == kNumber:
			text := fromUnits(source[skip(n.pos):n.end])
			return strings.HasPrefix(text, "0x") || strings.HasPrefix(text, "0X") || !strings.ContainsAny(text, ".eE")
		case n.kind == kPrefixUnary && n.op == kMinus:
			return whole(n.kids[0])
		case n.kind == kConditional:
			return whole(n.kids[2]) && whole(n.kids[4])
		case n.kind == kBinary && arithmeticOps[n.kids[1].kind]:
			return whole(n.kids[0]) && whole(n.kids[2])
		}
		return false
	}
	var visit func(n *node)
	visit = func(n *node) {
		if slices.Contains(typeNodes, n.kind) {
			return
		}
		// `-(1 + 1)` is one constant with its sum
		negated := n.kind == kPrefixUnary && n.op == kMinus && plain(n.kids[0]).kind != kNumber
		if (negated || n.kind == kBinary && arithmeticOps[n.kids[1].kind]) && whole(n) && !besideAnother(n) {
			out = append(out, span{from: skip(n.pos), to: n.end})
			return
		}
		for _, k := range n.kids {
			visit(k)
		}
	}
	visit(root)
	return out
}

// widened lists the `ref(false)` and `ref("")` written without saying what they hold. A cell
// started with a literal holds any value of that kind, not only that one.
func widened(root *node) (callees []*node, kinds []string) {
	var visit func(n *node)
	visit = func(n *node) {
		if n.kind == kCall && n.kids[0].kind == kIdentifier && n.kids[0].text == "ref" && len(n.kids) == 2 {
			switch n.kids[1].kind {
			case kTrue, kFalse:
				callees, kinds = append(callees, n.kids[0]), append(kinds, "<boolean>")
			case kString, kPlainText:
				callees, kinds = append(callees, n.kids[0]), append(kinds, "<string>")
			}
		}
		for _, k := range n.kids {
			visit(k)
		}
	}
	visit(root)
	return callees, kinds
}

// wildcards lists the calls of `match` that have a `_` arm.
func wildcards(root *node) (out []*node) {
	var visit func(n *node)
	visit = func(n *node) {
		if n.kind == kCall && n.kids[0].kind == kIdentifier && n.kids[0].text == "match" {
			if args := callArgs(n); len(args) == 2 && args[1].kind == kObjectLit {
				for _, p := range args[1].kids {
					if len(p.kids) > 0 && p.kids[0].text == "_" {
						out = append(out, n.kids[0])
						break
					}
				}
			}
		}
		for _, k := range n.kids {
			visit(k)
		}
	}
	visit(root)
	return out
}

// numberTags names the fields that some declared union gives a number as their type.
func numberTags(root *node) map[string]bool {
	out := map[string]bool{}
	var walk func(n *node, inUnion bool)
	walk = func(n *node, inUnion bool) {
		if inUnion && n.kind == kPropertySig {
			last := n.kids[len(n.kids)-1]
			if last.kind == kLiteralType && len(last.kids) > 0 && last.kids[0].kind == kNumber {
				for _, k := range n.kids {
					if k.kind == kIdentifier {
						out[k.text] = true
						break
					}
				}
			}
		}
		for _, k := range n.kids {
			walk(k, inUnion || n.kind == kUnionType)
		}
	}
	walk(root, false)
	return out
}

// numericWritten matches a written type that is a kind of number.
var numericWritten = regexp.MustCompile(`^(Int|Int32|Byte|number|Finite|Positive|(Integer|Natural|NonZero)(<[^<>]*>)?|Between<[^<>]*>)$`)

// numericTypes gives the numeric type written for the value of an expression, by the constant it
// is bound to or the result of the function it is the body of, and "" where there is none.
func numericTypes(root *node, source []uint16, skip func(int) int) func(n *node) string {
	written := func(t *node) string {
		return strings.Join(strings.Fields(fromUnits(source[skip(t.pos):t.end])), " ")
	}
	aliases := map[string]string{}
	for _, s := range root.kids {
		if s.kind == kTypeAlias {
			if name := s.child(kIdentifier); name != nil {
				aliases[name.text] = written(s.kids[len(s.kids)-1])
			}
		}
	}
	number := func(t *node) string {
		said := written(t)
		meant := said
		for range 8 {
			if next, ok := aliases[meant]; ok {
				meant = next
			}
		}
		if numericWritten.MatchString(meant) {
			return said
		}
		return ""
	}
	return func(n *node) string {
		for up := n.parent; up != nil; n, up = up, up.parent {
			switch up.kind {
			case kParen, kReturn, kBlock:
			case kConditional:
				if up.kids[0] == n {
					return ""
				}
			case kVarDecl:
				if len(up.kids) > 2 && up.kids[len(up.kids)-1] == n {
					return number(up.kids[1])
				}
				return ""
			case kArrowFn:
				if result := parts(up).result; result != nil && up.kids[len(up.kids)-1] == n {
					return number(result)
				}
				return ""
			default:
				return ""
			}
		}
		return ""
	}
}

// wholeNumbers lists the integer literals of a file that stand for values: not those in types,
// nor those a signature reads as types.
func wholeNumbers(root *node, source []uint16, skip func(int) int) (out []span) {
	// a number that tells the cases of a union apart is a constant of the type, and stays one
	telling := numberTags(root)
	// operands of `+`, `<` and the like are floating-point: no integer has these operators
	operand := map[*node]bool{}
	// an arm of `match` is typed by a catch-all, which must not become the number's type
	result := map[*node]bool{}
	// an arm, or what `pure` carries, takes no type from around it: what the program wrote for
	// the whole expression is handed to the numbers there
	asked := map[*node]string{}
	numeric := numericTypes(root, source, skip)
	expected := ""
	var resultOf func(n *node)
	resultOf = func(n *node) {
		switch n.kind {
		case kParen:
			resultOf(n.kids[0])
		case kConditional:
			for _, k := range n.kids[1:] {
				resultOf(k)
			}
		case kObjectLit:
			for _, p := range n.kids {
				if len(p.kids) > 0 {
					resultOf(p.kids[len(p.kids)-1])
				}
			}
		case kArrowFn:
			if parts(n).result != nil { // the arm says what it gives: its numbers are of that type
				return
			}
			if body := n.kids[len(n.kids)-1]; body.kind != kBlock {
				resultOf(body)
			} else {
				for _, s := range body.kids {
					if s.kind == kReturn && len(s.kids) > 0 {
						resultOf(s.kids[0])
					}
				}
			}
		default:
			result[n] = true
			asked[n] = expected
		}
	}
	inArm := 0
	arms := map[*node]bool{}
	var visit func(n *node, exempt bool)
	visit = func(n *node, exempt bool) {
		if slices.Contains(typeNodes, n.kind) {
			return
		}
		if n.kind == kPropAssign && len(n.kids) == 2 && telling[n.kids[0].text] && n.kids[1].kind == kNumber {
			return
		}
		if n.kind == kElement { // `t[0]`: the position is not a value
			visit(n.kids[0], exempt)
			return
		}
		number := n
		if n.kind == kPrefixUnary && n.op == kMinus && len(n.kids) == 1 && n.kids[0].kind == kNumber {
			number = n.kids[0]
		}
		if number.kind == kNumber {
			from := skip(n.pos)
			text := fromUnits(source[from:n.end])
			hex := strings.Contains(text, "0x") || strings.Contains(text, "0X")
			if !exempt && !operand[n] && !strings.Contains(text, ".") && (hex || !strings.ContainsAny(text, "eE")) {
				out = append(out, span{from: from, to: n.end, plain: result[n] && asked[n] == "", as: asked[n]})
			}
			return
		}
		if n.kind == kBinary && floatOperators[n.kids[1].kind] {
			var mark func(side *node)
			mark = func(side *node) {
				switch side.kind {
				case kParen:
					mark(side.kids[0])
				case kConditional:
					mark(side.kids[2])
					mark(side.kids[4])
				default:
					operand[side] = true
				}
			}
			mark(n.kids[0])
			mark(n.kids[2])
		}
		// Nothing asks anything of a number a method is called on: it is an `Int`.
		if n.kind == kPropAccess {
			receiver := n.kids[0]
			for receiver.kind == kParen {
				receiver = receiver.kids[0]
			}
			result[receiver] = true
		}
		// inside an arm, the start of a `fold` would take the arm's catch-all for its type
		if n.kind == kCall && n.kids[0].kind == kPropAccess && n.kids[0].kids[len(n.kids[0].kids)-1].text == "fold" && inArm > 0 {
			if args := callArgs(n); len(args) > 0 {
				result[args[0]] = true
			}
		}
		if n.kind == kCall && n.kids[0].kind == kIdentifier && n.kids[0].text == "match" {
			if args := callArgs(n); len(args) == 2 && args[1].kind == kObjectLit {
				expected = numeric(n)
				for _, arm := range args[1].kids {
					if value := arm.kids[len(arm.kids)-1]; value.kind == kArrowFn {
						resultOf(value)
						arms[value] = true
					}
				}
				expected = ""
			}
		}
		// `.case(p, f)` and `.else(f)` of a chain: the whole chain is what has the type
		if n.kind == kCall && n.kids[0].kind == kPropAccess && slices.Contains([]string{"case", "when", "else"}, n.kids[0].kids[len(n.kids[0].kids)-1].text) && chooses(n.kids[0]) {
			whole := n
			for whole.parent.kind == kPropAccess && whole.parent.parent.kind == kCall {
				whole = whole.parent.parent
			}
			if args := callArgs(n); len(args) > 0 && args[len(args)-1].kind == kArrowFn {
				if expected = numeric(whole); expected != "" {
					resultOf(args[len(args)-1])
				}
				expected = ""
			}
		}
		if n.kind == kYield && len(n.kids) > 0 {
			if value := n.kids[len(n.kids)-1]; value.kind == kCall && value.kids[0].kind == kIdentifier && value.kids[0].text == "pure" {
				if args := callArgs(value); len(args) == 1 {
					if expected = numeric(n); expected != "" {
						resultOf(args[0])
					}
					expected = ""
				}
			}
		}
		// The sides of a grid, the index into a vector of known length, and patterns, whose
		// literals say which values are handled, are read as types.
		literalArguments := 0
		if n.kind == kCall && len(n.kids) > 0 {
			switch callee := n.kids[0]; {
			case callee.kind == kIdentifier && callee.text == "gridOf":
				literalArguments = 2
			case callee.kind == kPropAccess && callee.kids[len(callee.kids)-1].text == "nth":
				literalArguments = 1
			case callee.kind == kPropAccess && slices.Contains([]string{"case", "when"}, callee.kids[len(callee.kids)-1].text) && chooses(callee):
				literalArguments = 1
			}
		}
		arguments := map[*node]bool{}
		if literalArguments > 0 {
			for _, a := range callArgs(n)[:min(literalArguments, len(callArgs(n)))] {
				arguments[a] = true
			}
		}
		if arms[n] {
			inArm++
			defer func() { inArm-- }()
		}
		for _, k := range n.kids {
			visit(k, exempt || arguments[k])
		}
	}
	visit(root, false)
	return out
}

// chainOpener is what `match(v)`, the head of a chain of patterns, is called inside.
const chainOpener = "__choose"

// opensChain reports `match(v)` with no arms.
func opensChain(n *node) bool {
	return n.kind == kCall && n.kids[0].kind == kIdentifier && n.kids[0].text == "match" && len(callArgs(n)) == 1
}

// chooses reports a method of a `match(v)...` chain, whose first argument is a pattern.
func chooses(n *node) bool {
	for len(n.kids) > 0 {
		if opensChain(n) {
			return true
		}
		n = n.kids[0]
	}
	return false
}

var floatOperators = map[int]bool{kPlus: true, kMinus: true, kStar: true, kSlash: true,
	kLess: true, kGreater: true, kLessEq: true, kGreaterEq: true, kEquals3: true, kNotEq3: true}

// Everything put into a file for the checker is an insertion at a place in what was written,
// or blanks over an operator. Positions therefore map back however many rounds there are.
type insertion struct {
	at, class, width int // where; closes before joins before opens; how wide the piece wrapped is
	text             string
}

const (
	closes = iota
	joins
	opens
)

// rewriting collects insertions and blanks to apply to the source in one go.
type rewriting struct {
	base   []uint16
	edits  []insertion
	blanks []span
}

// wrap puts text before and after a piece of the file.
func (w *rewriting) wrap(piece span, before, after string) {
	width := piece.to - piece.from
	w.edits = append(w.edits, insertion{piece.from, opens, width, before}, insertion{piece.to, closes, width, after})
}

// number wraps a literal so the checker sees it as an integer unless its context says otherwise.
func (w *rewriting) number(n span) {
	switch {
	case n.as != "":
		w.wrap(n, "__n<"+n.as+">(", literalClose)
	case n.plain:
		w.wrap(n, plainOpen, literalClose)
	default:
		w.wrap(n, literalOpen, literalClose)
	}
}

// render writes the file as the checker is to read it.
func (w *rewriting) render() (string, shift) {
	units := w.base
	if len(w.blanks) > 0 {
		units = slices.Clone(units)
	}
	added := 0
	for _, e := range w.edits {
		added += len(e.text)
	}
	for _, b := range w.blanks {
		for i := b.from; i < b.to; i++ {
			units[i] = ' '
		}
	}
	// at one place, what closes comes first, inner before outer, and what opens comes last,
	// outer before inner
	sort.SliceStable(w.edits, func(i, j int) bool {
		a, b := w.edits[i], w.edits[j]
		switch {
		case a.at != b.at:
			return a.at < b.at
		case a.class != b.class:
			return a.class < b.class
		case a.class == opens:
			return a.width > b.width
		}
		return a.width < b.width
	})
	out := make([]byte, 0, len(units)+added)
	s := shift{base: &program{source: w.base}, blank: map[int]int{}}
	for _, b := range w.blanks {
		s.blank[b.from] = b.to
	}
	s.at, s.added = make([]int, 0, len(w.edits)), make([]int, 0, len(w.edits))
	done := 0
	added = 0
	for _, e := range w.edits {
		out = appendUnits(out, units[done:e.at])
		out = append(out, e.text...)
		done, added = e.at, added+len(e.text)
		s.at, s.added = append(s.at, e.at), append(s.added, added)
	}
	return string(appendUnits(out, units[done:])), s
}
