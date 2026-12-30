// Integers have `+ - * / % < <= > >= === !==`, as numbers do in a language with a class of
// numbers. The checker underneath has these only for floating point, so where an operand is
// an integer it is given the method instead: `a + b` is read as `a.__add(b)`. Which operands
// are integers only the checker can say, and a name bound to `a + b` has no type until that
// has been rewritten, so this goes round until nothing more is found.
package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// sized finds an integer that is not the 64-bit one.
var sized = regexp.MustCompile(`Integer<"(i8|i16|i32|u8|u16|u32|u64)">`)

var integerMethods = map[int]string{kPlus: "__add", kMinus: "__sub", kStar: "__mul", kSlash: "__div", kPercent: "__rem",
	kLess: "__lt", kGreater: "__gt", kLessEq: "__le", kGreaterEq: "__ge", kEquals3: "__eq", kNotEq3: "__eq"}

// operandKind says what an operator's operand is, which decides what Go it becomes.
type operandKind int

const (
	unknownOperand operandKind = iota // not typed yet
	otherOperand
	integerOperand
	literalOperand // a number written plainly: it is whatever the other side is
	dataOperand    // a record, union, list, option: compared all the way down
)

// operatorPass rewrites `+` and `===` into typed calls before the checker sees them, so errors stay exact.
type operatorPass struct {
	p       *program
	file    string // the handle part that names this file
	shift   shift
	view    *program // for skipping trivia in the text the checker read
	kinds   map[*node]operandKind
	done    map[*node]bool // operators already written as methods
	wrapped map[span]bool  // numbers already marked
	types   map[int]tsType
	wanted  []*node
	// known holds the names this round has made integers of, with their size where it is not
	// `Int`: the checker learns it only next round, and a chain of names would take one round a
	// link. Only a name declared once in the file is carried, so that it can mean one thing
	known    map[string]string
	declared map[string]int
	telling  map[string]bool // fields whose number tells a union's cases apart
	// asked again at every level of a long sum, so each node's answer is kept
	literals map[*node]bool
}

// operatorsIn lists the operators of a tree, innermost first.
func operatorsIn(n *node, out []*node) []*node {
	for _, k := range n.kids {
		out = operatorsIn(k, out)
	}
	if n.kind == kBinary && integerMethods[n.kids[1].kind] != "" || n.kind == kPrefixUnary && n.op == kMinus {
		out = append(out, n)
	}
	return out
}

// plain strips parentheses.
func plain(n *node) *node {
	for n.kind == kParen {
		n = n.kids[0]
	}
	return n
}

// isNumber reports a whole number written plainly: with a point or an exponent it is a float.
func (o *operatorPass) isNumber(n *node) bool {
	n = plain(n)
	if n.kind == kPrefixUnary && n.op == kMinus {
		n = n.kids[0]
	}
	if n.kind != kNumber {
		return false
	}
	text := o.view.sourceOf(n)
	return strings.HasPrefix(text, "0x") || strings.HasPrefix(text, "0X") || !strings.ContainsAny(text, ".eE")
}

// isLiteral reports a constant written with numbers alone, `3`, `2 * 8`, `b ? 1 : 2`: it is
// of whatever kind stands beside it.
func (o *operatorPass) isLiteral(n *node) bool {
	n = plain(n)
	if known, ok := o.literals[n]; ok {
		return known
	}
	answer := o.literal(n)
	o.literals[n] = answer
	return answer
}

// literal is isLiteral worked out.
func (o *operatorPass) literal(n *node) bool {
	switch {
	case o.isNumber(n):
		return true
	case n.kind == kBinary && integerMethods[n.kids[1].kind] != "":
		switch n.kids[1].kind {
		case kPlus, kMinus, kStar, kSlash, kPercent:
			return o.isLiteral(n.kids[0]) && o.isLiteral(n.kids[2])
		}
	case n.kind == kConditional:
		return o.isLiteral(n.kids[2]) && o.isLiteral(n.kids[4])
	case n.kind == kPrefixUnary && n.op == kMinus:
		return o.isLiteral(n.kids[0]) // `-(1 + 1)` is as much a constant as `-2`
	}
	return false
}

// kind says what an operand is: from the operator it is, or from what the checker inferred.
func (o *operatorPass) kind(n *node) operandKind {
	n = plain(n)
	if k, ok := o.kinds[n]; ok {
		return k
	}
	if o.isLiteral(n) {
		return literalOperand
	}
	// `c ? 0 : total` is what its arms are, not what the checker makes of an unsettled `0`
	if n.kind == kConditional {
		one, other := o.kind(n.kids[2]), o.kind(n.kids[4])
		if one == integerOperand && (other == integerOperand || other == literalOperand) ||
			other == integerOperand && one == literalOperand {
			return integerOperand
		}
	}
	if n.kind == kIdentifier {
		if _, ok := o.known[n.text]; ok {
			return integerOperand
		}
	}
	if t, ok := o.types[n.index]; ok {
		return o.classify(t)
	}
	return unknownOperand
}

// classify reports whether a type is one of the integers, sized, ranged or signed.
func (o *operatorPass) classify(t tsType) operandKind {
	id := t.ID
	said := o.p.typeString(id)
	if said == "any" || said == "" {
		return unknownOperand
	}
	// a type parameter bounded by an integer is one, as far as its operators go
	if bareName.MatchString(said) && said != "Int" {
		if limit, ok := o.p.bound(t); ok && o.classify(limit) == integerOperand {
			return integerOperand
		}
	}
	if members := o.p.members(t); len(members) > 1 {
		// which sorts of value the union offers: only one sort has Go's operators
		sorts := map[string]bool{}
		for _, m := range members {
			switch kind := o.classify(m); {
			case kind == integerOperand:
				sorts["integer"] = true
			case kind == dataOperand:
				sorts["data"] = true
			default:
				said := o.p.typeString(m.ID)
				switch {
				case said == "string" || strings.HasPrefix(said, `"`):
					sorts["text"] = true
				case said == "true" || said == "false" || said == "boolean":
					sorts["boolean"] = true
				default:
					sorts["number"] = true
				}
			}
		}
		switch {
		case len(sorts) == 1 && sorts["integer"]:
			return integerOperand
		case len(sorts) == 1 && sorts["data"]:
			return dataOperand
		case len(sorts) == 1:
			return otherOperand
		case len(sorts) == 2 && sorts["integer"] && sorts["number"]: // an arm is not yet what it will be
			return unknownOperand
		}
		return dataOperand // `Int | string`, `Int | { a: Int }`: compared as data, whatever it holds
	}
	// `Between<1, 64>` is an `Int` and more: what matters is that one part is an integer
	if t.Flags&flagIntersection != 0 {
		var parts []tsType
		check(json.Unmarshal(o.p.call("getTypesOfType", o.p.args(map[string]any{"objectId": t.ID})), &parts))
		for _, part := range parts {
			if o.classify(part) == integerOperand {
				return integerOperand
			}
		}
	}
	plain := true
	for alternative := range strings.SplitSeq(o.p.expanded(id), " | ") {
		for part := range strings.SplitSeq(alternative, " & ") {
			part = strings.TrimLeft(part, "(")
			if strings.HasPrefix(part, `Integer<"`) {
				return integerOperand
			}
			if !primitivePart.MatchString(strings.TrimRight(part, ")")) {
				plain = false
			}
		}
	}
	if plain {
		return otherOperand
	}
	return dataOperand
}

// offersInt matches a union one of whose parts is the integer.
var offersInt = regexp.MustCompile(`Integer<"i64">|\bInt\b`)

// bounded reports an operand whose type is a parameter bounded by flat values.
func (o *operatorPass) bounded(side *node) bool {
	t, ok := o.types[plain(side).index]
	if !ok || t.ID == 0 {
		return false
	}
	var limit tsType
	check(json.Unmarshal(o.p.call("getBaseConstraintOfType", o.p.args(map[string]any{"type": t.ID})), &limit))
	if limit.ID == 0 || limit.ID == t.ID {
		return false
	}
	for part := range strings.SplitSeq(o.p.expanded(limit.ID), " | ") {
		if !primitivePart.MatchString(part) && !offersInt.MatchString(part) && !strings.HasPrefix(part, `Integer<"`) {
			return false
		}
	}
	return true
}

// wholes reports a type made of whole numbers' literals only.
func (o *operatorPass) wholes(t tsType) bool {
	return !slices.ContainsFunc(o.p.members(t), func(m tsType) bool { return !wholeText.MatchString(o.p.typeString(m.ID)) })
}

// wholeText is a whole number's literal type.
var wholeText = regexp.MustCompile(`^-?\d+$`)

// bareName is a type said by one capitalised word, as a type parameter is.
var bareName = regexp.MustCompile(`^[A-Z]\w*$`)

// bound is what a type parameter is bounded by, if t is one and has a bound.
func (p *program) bound(t tsType) (tsType, bool) {
	var limit tsType
	check(json.Unmarshal(p.call("getBaseConstraintOfType", p.args(map[string]any{"type": t.ID})), &limit))
	return limit, limit.ID != 0 && limit.ID != t.ID
}

// primitivePart is text, a float or a boolean, or one of their literal values.
var primitivePart = regexp.MustCompile(`^(string|number|boolean|true|false|".*"|-?[0-9.]+|\{ readonly \[\w+\]: .*)$`)

// besideAnother reports a constant that is one side of an operator: what stands on the
// other side says which numbers it is made of.
func besideAnother(n *node) bool {
	at, up := n, n.parent
	for up.kind == kParen || up.kind == kPrefixUnary && up.op == kMinus || up.kind == kConditional && up.kids[0] != at {
		at, up = up, up.parent
	}
	return up.kind == kBinary && integerMethods[up.kids[1].kind] != ""
}

// constantCall is the `__c(...)` around a constant, if n is what it asks about.
func constantCall(n *node) *node {
	up := n.parent
	for up.kind == kParen || up.kind == kPrefixUnary && up.op == kMinus {
		up = up.parent
	}
	if up.kind == kCall && up.kids[0].kind == kIdentifier && up.kids[0].text == "__c" {
		return up
	}
	return nil
}

// rewrite adds what the operators of one tree need, and reports whether it added anything.
// Which `===` compares data is decided only when the arithmetic has settled: until then an
// operand may still look like something it is not.
func (o *operatorPass) rewrite(root *node, w *rewriting, settled bool) bool {
	found := operatorsIn(root, nil)
	o.known, o.declared = map[string]string{}, map[string]int{}
	var count func(x *node)
	count = func(x *node) {
		if (x.kind == kParameter || x.kind == kBinding || x.kind == kVarDecl) && len(x.kids) > 0 {
			for _, id := range identifiers(x.kids[0]) {
				o.declared[id]++
			}
		}
		for _, k := range x.kids {
			count(k)
		}
	}
	count(root)
	var locations []string
	var asked []*node
	for _, n := range found {
		sides := []*node{n.kids[0]}
		if n.kind == kBinary {
			sides = []*node{n.kids[0], n.kids[2]}
		}
		var ask func(side *node)
		ask = func(side *node) {
			if side = plain(side); o.isLiteral(side) {
				return
			}
			asked = append(asked, side)
			locations = append(locations, fmt.Sprintf("%d.%s", side.index, o.file))
			if side.kind == kConditional {
				ask(side.kids[2])
				ask(side.kids[4])
			}
		}
		for _, side := range sides {
			ask(side)
		}
	}
	if len(locations) > 0 {
		var types []tsType
		check(json.Unmarshal(o.p.call("getTypeAtLocations", o.p.args(map[string]any{"locations": locations})), &types))
		for i, t := range types {
			if i < len(asked) && t.ID != 0 {
				o.types[asked[i].index] = t
			}
		}
		o.p.warm(types)
	}
	added := o.blocks(root, w)
	original := func(n *node) span {
		return span{from: o.shift.original(o.view.skipTrivia(n.pos)), to: o.shift.original(n.end)}
	}
	// `v.n` of `{ n: 0 } | { n: 1 }` is typed `0 | 1`, or `0` where the case is known, and neither
	// has integer arithmetic: beside an operator it is read as the `Int` it is
	for _, n := range asked {
		up := n.parent
		for up.kind == kParen {
			up = up.parent
		}
		// `===` needs no arithmetic, and on the tag as written it narrows the value
		if up.kind == kBinary && (up.kids[1].kind == kEquals3 || up.kids[1].kind == kNotEq3) {
			continue
		}
		if t, ok := o.types[n.index]; ok && n.kind == kPropAccess && o.telling[n.kids[len(n.kids)-1].text] && o.wholes(t) {
			if piece := original(n); !o.wrapped[piece] {
				o.wrapped[piece], added = true, true
				// of no width, so that whatever else wraps the same piece goes around it
				w.edits = append(w.edits, insertion{piece.from, opens, 0, constantOpen}, insertion{piece.to, closes, 0, literalClose})
				o.kinds[n] = unknownOperand // decided next round, when it has its new type
			}
		}
	}
	// sizeOf is the written type of a sized integer found in an operand, or nothing for `Int`:
	// a number on the left is read before what it stands beside, and has to be told
	var sizeOf, sizeIn func(side *node) string
	sizes := map[*node]string{}
	sizeOf = func(side *node) string {
		side = plain(side)
		size, ok := sizes[side]
		if !ok {
			size = sizeIn(side)
			sizes[side] = size
		}
		return size
	}
	sizeIn = func(side *node) string {
		if t, ok := o.types[side.index]; ok && t.ID != 0 {
			if m := sized.FindStringSubmatch(o.p.typeString(t.ID) + " " + o.p.expanded(t.ID)); m != nil {
				return `Integer<"` + m[1] + `">`
			}
		}
		switch side.kind {
		case kIdentifier:
			return o.known[side.text]
		case kBinary:
			return cmp.Or(sizeOf(side.kids[0]), sizeOf(side.kids[2]))
		case kConditional:
			return cmp.Or(sizeOf(side.kids[2]), sizeOf(side.kids[4]))
		}
		return ""
	}
	number := func(side *node, size string) {
		piece := original(plain(side))
		text := fromUnits(w.base[piece.from:piece.to])
		hex := strings.HasPrefix(strings.TrimLeft(text, "- "), "0x")
		if !o.wrapped[piece] && (hex || !strings.ContainsAny(text, ".eE")) {
			o.wrapped[piece] = true
			if size != "" {
				w.wrap(piece, "__n<"+size+">(", literalClose)
				return
			}
			w.number(span{from: piece.from, to: piece.to})
		}
	}
	// negate writes `-x` as `0 - x`, the zero of x's size; around is the size of the operator it
	// stands in, for a constant that has none of its own
	around := ""
	negate := func(n *node, size string) {
		if o.done[n] {
			return
		}
		o.done[n] = true
		whole, operand := original(n), original(n.kids[0])
		w.blanks = append(w.blanks, span{from: whole.from, to: whole.from + 1})
		zero := plainOpen + "0"
		if size != "" {
			zero = "__n<" + size + ">(0"
		}
		w.wrap(operand, zero+literalClose+".__sub(", ")")
		added = true
	}
	// method writes `left op right` as a call on `left`.
	var method func(n *node)
	// integral marks every number of a constant as a whole one, and its operators with it.
	var integral func(side *node, size string)
	integral = func(side *node, size string) {
		switch inner := plain(side); {
		case o.isNumber(inner):
			number(inner, size)
		case inner.kind == kBinary:
			method(inner)
		case inner.kind == kPrefixUnary && inner.op == kMinus:
			integral(inner.kids[0], size)
			negate(inner, cmp.Or(size, around))
		case inner.kind == kConditional:
			integral(inner.kids[2], size)
			integral(inner.kids[4], size)
		}
	}
	method = func(n *node) {
		if o.done[n] {
			return
		}
		o.done[n] = true
		left, operator, right := n.kids[0], n.kids[1], n.kids[2]
		// a constant inside has the size of the operator it stands in
		outer := around
		size := cmp.Or(sizeOf(left), sizeOf(right), outer)
		around = size
		// only the left is told: on the right the method's own parameter says what is wanted,
		// which for a divisor is more than a size
		var settle func(side *node, size string)
		settle = func(side *node, size string) {
			switch inner := plain(side); {
			case o.isLiteral(inner):
				integral(inner, size)
			case inner.kind == kConditional:
				settle(inner.kids[2], size)
				settle(inner.kids[4], size)
			}
		}
		settle(left, size)
		settle(right, "")
		around = outer
		whole, at := original(n), original(operator)
		// a method needs no brackets after a name, a number, a call or what is already in them
		bracket := true
		switch left.kind {
		case kIdentifier, kPropAccess, kCall, kParen, kNumber:
			bracket = false
		case kBinary:
			bracket = o.kinds[left] != integerOperand && !o.isLiteral(left)
		}
		if bracket {
			w.wrap(original(left), "(", ")")
		}
		if operator.kind == kNotEq3 {
			w.wrap(whole, "!", "")
		}
		w.blanks = append(w.blanks, at)
		w.edits = append(w.edits, insertion{at.from, joins, 0, "." + integerMethods[operator.kind] + "("},
			insertion{whole.to, closes, whole.to - whole.from, ")"})
		added = true
	}
	for _, n := range found {
		if n.kind == kPrefixUnary {
			if o.isNumber(n) || o.done[n] || o.kind(n.kids[0]) != integerOperand {
				continue
			}
			o.kinds[n] = integerOperand
			negate(n, sizeOf(n.kids[0]))
			continue
		}
		left, operator, right := n.kids[0], n.kids[1], n.kids[2]
		if o.done[n] {
			continue
		}
		l, r := o.kind(left), o.kind(right)
		integer := l == integerOperand && (r == integerOperand || r == literalOperand) ||
			r == integerOperand && l == literalOperand
		comparison := operator.kind != kPlus && operator.kind != kMinus && operator.kind != kStar &&
			operator.kind != kSlash && operator.kind != kPercent
		if l == literalOperand && r == literalOperand {
			// `const half = 7 / 2`: nothing but the place says which these are, and the
			// place has been asked, by `__c`, once every block has its name
			if call := constantCall(n); call != nil && settled {
				var t []tsType
				check(json.Unmarshal(o.p.call("getTypeAtLocations", o.p.args(map[string]any{"locations": []string{fmt.Sprintf("%d.%s", call.index, o.file)}})), &t))
				integer = len(t) == 1 && t[0].ID != 0 && o.classify(t[0]) == integerOperand
				// the place also says the size, for every number of the constant
				if integer {
					if m := sized.FindStringSubmatch(o.p.typeString(t[0].ID) + " " + o.p.expanded(t[0].ID)); m != nil {
						around = `Integer<"` + m[1] + `">`
					}
				}
			}
		}
		if settled && (operator.kind == kEquals3 || operator.kind == kNotEq3) && (l == dataOperand || r == dataOperand) {
			o.done[n] = true
			o.kinds[n] = otherOperand
			for _, pair := range [][2]*node{{n.kids[0], n.kids[2]}, {n.kids[2], n.kids[0]}} {
				if t, ok := o.types[plain(pair[1]).index]; ok && o.isLiteral(plain(pair[0])) && offersInt.MatchString(o.p.typeString(t.ID)+" "+o.p.expanded(t.ID)) {
					number(pair[0], "")
				}
			}
			whole, at := original(n), original(operator)
			negation := ""
			if operator.kind == kNotEq3 {
				negation = "!"
			}
			form := "__same("
			if o.bounded(n.kids[0]) {
				form = "__flat("
			}
			w.wrap(whole, negation+form, ")")
			w.blanks = append(w.blanks, at)
			w.edits = append(w.edits, insertion{at.from, joins, 0, ","})
			added = true
			continue
		}
		if !integer {
			// a constant has no kind of its own, and is left for what it stands beside
			if !comparison && !o.isLiteral(n) {
				o.kinds[n] = otherOperand
				if l == unknownOperand || r == unknownOperand {
					o.kinds[n] = unknownOperand
				}
			}
			continue
		}
		o.kinds[n] = integerOperand
		if comparison {
			o.kinds[n] = otherOperand
		} else {
			o.define(n, cmp.Or(sizeOf(left), sizeOf(right)))
		}
		method(n)
		around = ""
	}
	return added
}

// define notes the name an integer sum is the value of, if it is one's.
func (o *operatorPass) define(n *node, size string) {
	up := n.parent
	for up != nil && up.kind == kParen {
		up = up.parent
	}
	if up != nil && up.kind == kVarDecl && up.kids[0].kind == kIdentifier && o.declared[up.kids[0].text] == 1 {
		o.known[up.kids[0].text] = size
	}
}
