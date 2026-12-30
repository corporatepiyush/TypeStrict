// One automaton for all the rules of a lexer, built from derivatives (Owens, Reppy and Turon,
// "Regular-expression derivatives re-examined"). A state is what each rule still has to
// read; there are finitely many once expressions that are alike are made identical, which
// the constructors here do. Characters are taken in classes no rule can tell apart.
package main

import (
	"fmt"
	"regexp/syntax"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

const (
	rxNone  = iota // matches nothing
	rxEmpty        // matches the empty text
	rxSet          // one character of a set
	rxCat
	rxAlt
	rxStar
)

// rx is a regular expression in canonical form, so equal derivatives become the same automaton state.
type rx struct {
	op, id   int
	set      []rune // ranges, as pairs, in order
	parts    []*rx
	nullable bool
}

// rxTable shares equal expressions and remembers derivatives, which keeps lexer construction small.
type rxTable struct {
	nodes   map[string]*rx
	derived map[[2]int]*rx
}

// newRxTable starts an empty table for one lexer.
func newRxTable() *rxTable { return &rxTable{map[string]*rx{}, map[[2]int]*rx{}} }

// intern returns the one node for an expression, building it only the first time.
func (t *rxTable) intern(op int, set []rune, parts []*rx) *rx {
	var key strings.Builder
	key.WriteString(strconv.Itoa(op))
	for _, r := range set {
		key.WriteString("," + strconv.Itoa(int(r)))
	}
	for _, p := range parts {
		key.WriteString(";" + strconv.Itoa(p.id))
	}
	if n, ok := t.nodes[key.String()]; ok {
		return n
	}
	n := &rx{op: op, id: len(t.nodes), set: set, parts: parts}
	switch op {
	case rxEmpty, rxStar:
		n.nullable = true
	case rxCat:
		n.nullable = parts[0].nullable && parts[1].nullable
	case rxAlt:
		n.nullable = slices.ContainsFunc(parts, func(p *rx) bool { return p.nullable })
	}
	t.nodes[key.String()] = n
	return n
}

// none matches nothing: the dead state.
func (t *rxTable) none() *rx { return t.intern(rxNone, nil, nil) }

// empty matches only the empty string.
func (t *rxTable) empty() *rx { return t.intern(rxEmpty, nil, nil) }

// ranges is the union of ranges, in order and apart.
func ranges(pairs []rune) []rune {
	type span struct{ lo, hi rune }
	var spans []span
	for i := 0; i+1 < len(pairs); i += 2 {
		spans = append(spans, span{pairs[i], pairs[i+1]})
	}
	slices.SortFunc(spans, func(a, b span) int { return int(a.lo - b.lo) })
	var out []rune
	for _, s := range spans {
		if n := len(out); n > 0 && s.lo <= out[n-1]+1 {
			out[n-1] = max(out[n-1], s.hi)
			continue
		}
		out = append(out, s.lo, s.hi)
	}
	return out
}

// setOf matches one character from the given ranges.
func (t *rxTable) setOf(pairs []rune) *rx {
	if pairs = ranges(pairs); len(pairs) == 0 {
		return t.none()
	}
	return t.intern(rxSet, pairs, nil)
}

// cat is "a then b", simplified so equivalent states merge.
func (t *rxTable) cat(a, b *rx) *rx {
	switch {
	case a.op == rxNone || b.op == rxNone:
		return t.none()
	case a.op == rxEmpty:
		return b
	case b.op == rxEmpty:
		return a
	case a.op == rxCat: // one way to bracket a sequence
		return t.cat(a.parts[0], t.cat(a.parts[1], b))
	}
	return t.intern(rxCat, nil, []*rx{a, b})
}

// alt is a set of choices: none twice, in no particular order, the single characters as one.
func (t *rxTable) alt(choices ...*rx) *rx {
	var flat []*rx
	var chars []rune
	var add func(c *rx)
	add = func(c *rx) {
		switch c.op {
		case rxNone:
		case rxSet:
			chars = append(chars, c.set...)
		case rxAlt:
			for _, p := range c.parts {
				add(p)
			}
		default:
			flat = append(flat, c)
		}
	}
	for _, c := range choices {
		add(c)
	}
	if len(chars) > 0 {
		flat = append(flat, t.setOf(chars))
	}
	slices.SortFunc(flat, func(a, b *rx) int { return a.id - b.id })
	flat = slices.Compact(flat)
	switch len(flat) {
	case 0:
		return t.none()
	case 1:
		return flat[0]
	}
	return t.intern(rxAlt, nil, flat)
}

// star is zero or more repeats, never nested.
func (t *rxTable) star(a *rx) *rx {
	switch a.op {
	case rxStar:
		return a
	case rxNone, rxEmpty:
		return t.empty()
	}
	return t.intern(rxStar, nil, []*rx{a})
}

// derive is what is left of r to match after the character c.
func (t *rxTable) derive(r *rx, class int, c rune) *rx {
	key := [2]int{r.id, class}
	if d, ok := t.derived[key]; ok {
		return d
	}
	var d *rx
	switch r.op {
	case rxNone, rxEmpty:
		d = t.none()
	case rxSet:
		d = t.none()
		for i := 0; i < len(r.set); i += 2 {
			if r.set[i] <= c && c <= r.set[i+1] {
				d = t.empty()
			}
		}
	case rxCat:
		a, b := r.parts[0], r.parts[1]
		d = t.cat(t.derive(a, class, c), b)
		if a.nullable {
			d = t.alt(d, t.derive(b, class, c))
		}
	case rxAlt:
		var each []*rx
		for _, p := range r.parts {
			each = append(each, t.derive(p, class, c))
		}
		d = t.alt(each...)
	case rxStar:
		d = t.cat(t.derive(r.parts[0], class, c), r)
	}
	t.derived[key] = d
	return d
}

// compile turns a rule's pattern into an expression, refusing what would mean something else
// under longest match.
func (t *rxTable) compile(pattern string) (*rx, error) {
	re, err := syntax.Parse(pattern, syntax.Perl)
	if err != nil {
		return nil, fmt.Errorf("%s", strings.TrimPrefix(err.Error(), "error parsing regexp: "))
	}
	var walk func(re *syntax.Regexp) (*rx, error)
	walk = func(re *syntax.Regexp) (*rx, error) {
		switch re.Op {
		case syntax.OpStar, syntax.OpPlus, syntax.OpQuest, syntax.OpRepeat:
			if re.Flags&syntax.NonGreedy != 0 {
				return nil, fmt.Errorf("a lexer takes the longest match: lazy repetition (`*?`) has no meaning here")
			}
		}
		var parts []*rx
		for _, sub := range re.Sub {
			p, err := walk(sub)
			if err != nil {
				return nil, err
			}
			parts = append(parts, p)
		}
		switch re.Op {
		case syntax.OpNoMatch:
			return t.none(), nil
		case syntax.OpEmptyMatch:
			return t.empty(), nil
		case syntax.OpLiteral:
			out := t.empty()
			for _, c := range slices.Backward(re.Rune) {

				pairs := []rune{c, c}
				if re.Flags&syntax.FoldCase != 0 {
					for f := unicode.SimpleFold(c); f != c; f = unicode.SimpleFold(f) {
						pairs = append(pairs, f, f)
					}
				}
				out = t.cat(t.setOf(pairs), out)
			}
			return out, nil
		case syntax.OpCharClass:
			return t.setOf(slices.Clone(re.Rune)), nil
		case syntax.OpAnyChar:
			return t.setOf([]rune{0, unicode.MaxRune}), nil
		case syntax.OpAnyCharNotNL:
			return t.setOf([]rune{0, '\n' - 1, '\n' + 1, unicode.MaxRune}), nil
		case syntax.OpCapture:
			return parts[0], nil
		case syntax.OpStar:
			return t.star(parts[0]), nil
		case syntax.OpPlus:
			return t.cat(parts[0], t.star(parts[0])), nil
		case syntax.OpQuest:
			return t.alt(parts[0], t.empty()), nil
		case syntax.OpRepeat:
			out := t.empty()
			if re.Max < 0 {
				out = t.star(parts[0])
			}
			for i := re.Min; i < re.Max; i++ {
				out = t.alt(t.empty(), t.cat(parts[0], out))
			}
			for range re.Min {
				out = t.cat(parts[0], out)
			}
			return out, nil
		case syntax.OpConcat:
			out := t.empty()
			for _, part := range slices.Backward(parts) {
				out = t.cat(part, out)
			}
			return out, nil
		case syntax.OpAlternate:
			return t.alt(parts...), nil
		}
		return nil, fmt.Errorf("anchors and word boundaries (`^`, `$`, `\\b`) have no meaning in a lexer rule")
	}
	return walk(re)
}

// automaton is the table a lexer runs: states by classes of characters.
type automaton struct {
	bounds []rune // where each class begins
	next   []int32
	accept []int16 // the rule that ends in a state, or -1
}

const maxStates = 4096

// build makes the automaton of the rules, in order of priority.
func (t *rxTable) build(rules []*rx) (automaton, error) {
	var a automaton
	bounds := []rune{0}
	for _, n := range t.nodes {
		for i := 0; i+1 < len(n.set); i += 2 {
			bounds = append(bounds, n.set[i])
			if n.set[i+1] < unicode.MaxRune {
				bounds = append(bounds, n.set[i+1]+1)
			}
		}
	}
	slices.Sort(bounds)
	a.bounds = slices.Compact(bounds)
	index := map[string]int{}
	var states [][]*rx
	state := func(of []*rx) int32 {
		var key strings.Builder
		dead := true
		for _, r := range of {
			key.WriteString(strconv.Itoa(r.id) + ",")
			dead = dead && r.op == rxNone
		}
		if dead {
			return -1
		}
		i, ok := index[key.String()]
		if !ok {
			i = len(states)
			index[key.String()] = i
			states = append(states, of)
		}
		return int32(i)
	}
	state(rules)
	for at := 0; at < len(states); at++ {
		if len(states) > maxStates {
			return a, fmt.Errorf("this lexer needs more than %d states; bound its repetitions", maxStates)
		}
		winner := slices.IndexFunc(states[at], func(r *rx) bool { return r.nullable })
		a.accept = append(a.accept, int16(winner))
		for class, c := range a.bounds {
			next := make([]*rx, len(rules))
			for i, r := range states[at] {
				next[i] = t.derive(r, class, c)
			}
			a.next = append(a.next, state(next))
		}
	}
	return a, nil
}
