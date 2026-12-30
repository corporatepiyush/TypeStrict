// `lexer({ ... })`: the rules are read from the literal, checked, and built into one table.
package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// lexRule is one named pattern of a `lexer`, or one to skip.
type lexRule struct {
	kind, pattern string
	skip          bool
	at            *node
}

// literalText is a string written in the source, the only kind of pattern readable at compile time.
func literalText(n *node) (string, bool) { return n.text, n.kind == kString || n.kind == kPlainText }

// lexRules reads the object literal of a lexer.
func (e *emitter) lexRules(literal *node) (rules []lexRule, ok bool) {
	if literal.kind != kObjectLit {
		e.fail(literal, "the rules of a lexer are written out: lexer({ number: \"\\\\d+\", space: skip(\" +\") })")
		return nil, false
	}
	for _, p := range literal.kids {
		if p.kind != kPropAssign || len(p.kids) < 2 {
			e.fail(p, "each rule is `kind: \"pattern\"` or `kind: skip(\"pattern\")`")
			return nil, false
		}
		// C14.7: `p.kids[0].text` is ALREADY unescaped by the TS AST decoder; do NOT strip
		// quotes again (which previously turned key `"'"` into `""`, crashing `1 << -1`!).
		rule := lexRule{kind: p.kids[0].text, at: p}
		value := p.kids[len(p.kids)-1]
		if value.kind == kCall && value.kids[0].kind == kIdentifier && value.kids[0].text == "skip" && len(callArgs(value)) == 1 {
			value, rule.skip = callArgs(value)[0], true
		}
		pattern, literally := literalText(value)
		if !literally {
			e.fail(value, "a rule's pattern is a literal, so that it can be checked")
			return nil, false
		}
		rule.pattern = pattern
		rules = append(rules, rule)
	}
	return rules, true
}

// lexer writes a lexer's table as a value of the package.
func (e *emitter) lexer(n *node) (string, *Type) {
	t := named(tOpaque, "Lexer")
	args := callArgs(n)
	if len(args) != 1 {
		return e.fail(n, "`lexer` takes its rules")
	}
	rules, ok := e.lexRules(args[0])
	if !ok {
		return "rt.Lexer{}", t
	}
	if len(rules) == 0 { // C14.6: reject empty lexer({}) instead of emitting 0-state panic DFA
		return e.fail(args[0], "a lexer needs at least one rule")
	}
	table := newRxTable()
	var expressions []*rx
	for _, r := range rules {
		expression, err := table.compile(r.pattern)
		switch {
		case err != nil:
			return e.fail(r.at, "%s", err)
		case expression.nullable:
			return e.fail(r.at, "the rule `%s` can match nothing, so the lexer would never fail; it needs at least one character", r.kind)
		}
		expressions = append(expressions, expression)
	}
	a, err := table.build(expressions)
	if err != nil {
		return e.fail(n, "%s", err)
	}
	for i, r := range rules {
		if !slices.Contains(a.accept, int16(i)) {
			return e.fail(r.at, "the rule `%s` never matches: the rules before it take everything it could; write it before them", r.kind)
		}
	}
	var kinds, skips []string
	for _, r := range rules {
		kinds, skips = append(kinds, strconv.Quote(r.kind)), append(skips, strconv.FormatBool(r.skip))
	}
	join := func(of int, each func(i int) int64) string {
		parts := make([]string, of)
		for i := range parts {
			parts[i] = strconv.FormatInt(each(i), 10)
		}
		return strings.Join(parts, ",")
	}
	e.lexers++
	name := fmt.Sprintf("lexer%d__", e.lexers)
	fmt.Fprintf(&e.decls, "var %s = rt.NewLexer([]rune{%s},\n[]int32{%s},\n[]int16{%s},\n[]string{%s},\n[]bool{%s})\n\n", name,
		join(len(a.bounds), func(i int) int64 { return int64(a.bounds[i]) }),
		join(len(a.next), func(i int) int64 { return int64(a.next[i]) }),
		join(len(a.accept), func(i int) int64 { return int64(a.accept[i]) }),
		strings.Join(kinds, ", "), strings.Join(skips, ", "))
	return name, t
}
