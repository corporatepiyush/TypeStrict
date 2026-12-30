// Every grammar is given the type of Krishnaswami and Yallop ("A typed, algebraic approach to
// parsing"): whether it can be empty, the tokens it can start with, and those that can follow
// a finished match and still extend it. A grammar whose type cannot be worked out, or whose
// parts could be read two ways, is refused; what is accepted parses in linear time with one
// token of lookahead. See docs/parsing.md.
package main

import (
	"cmp"
	"maps"
	"slices"
	"strings"
)

// grammarType records whether a grammar can be empty and which tokens start or may follow it.
type grammarType struct {
	null         bool
	first, flast map[string]bool
	lexer        string
}

// tokens is the union of token sets.
func tokens(sets ...map[string]bool) map[string]bool {
	out := map[string]bool{}
	for _, s := range sets {
		maps.Copy(out, s)
	}
	return out
}

// overlap names the tokens two sets share, for the ambiguity message.
func overlap(a, b map[string]bool) string {
	var both []string
	for k := range a {
		if b[k] {
			both = append(both, "`"+k+"`")
		}
	}
	slices.Sort(both)
	return strings.Join(both, ", ")
}

// bottom is a grammar that accepts nothing, where a recursive fixed point starts.
func (g grammarType) bottom() bool { return !g.null && len(g.first) == 0 }

// equal tells when the fixed point for a recursive grammar has stopped changing.
func (g grammarType) equal(h grammarType) bool {
	return g.null == h.null && maps.Equal(g.first, h.first) && maps.Equal(g.flast, h.flast)
}

// grammarBuilders are the library's ways of making a grammar.
var grammarBuilders = map[string]bool{"always": true, "choice": true, "optional": true, "many": true, "many1": true,
	"sepBy": true, "sepBy1": true, "enclosed": true, "chainLeft": true, "recursive": true}

// grammarChecker refuses ambiguous grammars at compile time, so parsing never backtracks.
type grammarChecker struct {
	c        *ruleChecker
	consts   map[string]*node // top-level constants, by name
	memo     map[string]*grammarType
	visiting map[string]bool
	seen     map[*node]bool
	quiet    bool // while a recursive grammar is being settled
	refused  bool
	depth    int
}

// grammarScope tracks the recursive names in view and whether each has consumed a token yet.
type grammarScope struct {
	bound     map[string]grammarType     // `recursive` names
	passed    map[string]grammarArgument // a helper's parameters: what was passed, and where
	unguarded map[string]bool            // `recursive` names used before any token is taken
}

// argument is a grammar given to a helper. It is typed where the helper uses it, so that a
// use after a token counts as one.
type grammarArgument struct {
	n *node
	s grammarScope
}

// sinceCall marks, among the unguarded, that no token has been taken since a helper began.
const sinceCall = "(call)"

// isGrammar tells grammar values from others by their checked (alias-expanded) type (`C12`).
func (g *grammarChecker) isGrammar(n *node) bool {
	id := g.c.typeOf(n).ID
	said := g.c.typeString(id)
	if strings.HasPrefix(said, "Grammar<") {
		return true
	}
	if strings.HasPrefix(g.c.unaliased(said), "Grammar<") {
		return true
	}
	return strings.HasPrefix(g.c.expanded(id), "Grammar<")
}

// fail reports an ambiguity once, staying silent during fixed-point rounds.
func (g *grammarChecker) fail(n *node, format string, args ...any) grammarType {
	if !g.quiet {
		g.refused = true
		g.c.fail(n, format, args...)
	}
	return grammarType{}
}

// grammars checks each grammar a program makes.
func (c *ruleChecker) grammars() {
	g := &grammarChecker{c: c, consts: map[string]*node{}, memo: map[string]*grammarType{}, visiting: map[string]bool{}, seen: map[*node]bool{}}
	var values []*node
	for _, s := range c.tree.root.kids {
		if s.kind != kVarStmt {
			continue
		}
		d := s.child(kVarDeclList).child(kVarDecl)
		g.consts[d.kids[0].text] = d.kids[len(d.kids)-1]
		values = append(values, d)
	}
	for _, d := range values {
		name, value := d.kids[0].text, d.kids[len(d.kids)-1]
		switch {
		case value.kind == kArrowFn && g.isGrammar(value.kids[len(value.kids)-1]):
			// a helper that makes a grammar is checked where it is called
		case value.kind != kArrowFn && g.isGrammar(value):
			g.constant(d.kids[0], name)
		default:
			g.walk(value)
		}
	}
}

// walk finds the grammars made anywhere else.
func (g *grammarChecker) walk(n *node) {
	if slices.Contains(typeNodes, n.kind) || g.seen[n] {
		return
	}
	if n.kind == kCall && g.isGrammar(n) {
		g.analyse(n, grammarScope{})
		return
	}
	for _, k := range n.kids {
		g.walk(k)
	}
}

// constant types a named grammar once and refuses one that refers to itself without `recursive`.
func (g *grammarChecker) constant(at *node, name string) grammarType {
	if t, ok := g.memo[name]; ok {
		return *t
	}
	if g.visiting[name] {
		return g.fail(at, "`%s` is made of itself: write it with `recursive((%s) => ...)`", name, name)
	}
	g.visiting[name] = true
	defer delete(g.visiting, name)
	quiet := g.quiet
	g.quiet = false // a constant does not depend on what is being settled around it
	t := g.analyse(g.consts[name], grammarScope{})
	g.quiet = quiet
	g.memo[name] = &t
	return t
}

// sequence is a followed by b, which was analysed with a's tokens in mind.
func (g *grammarChecker) sequence(at *node, a, b grammarType) grammarType {
	lexer := g.lexer(at, a, b)
	if a.bottom() || b.bottom() {
		return grammarType{lexer: lexer}
	}
	if both := overlap(a.flast, b.first); both != "" {
		g.fail(at, "it is not clear where the first part of this sequence ends: it could go on with %s, or the second part could begin there", both)
	}
	if a.null {
		if both := overlap(a.first, b.first); both != "" {
			g.fail(at, "the first part of this sequence may be empty, and both parts can start with %s: which of them is reading it is not clear", both)
		}
	}
	out := grammarType{null: a.null && b.null, first: a.first, flast: b.flast, lexer: lexer}
	if a.null {
		out.first = tokens(a.first, b.first)
	}
	if b.null {
		out.flast = tokens(b.flast, b.first, a.flast)
	}
	return out
}

// lexer requires both halves of a grammar to read the same tokens.
func (g *grammarChecker) lexer(at *node, a, b grammarType) string {
	if a.lexer != "" && b.lexer != "" && a.lexer != b.lexer {
		g.fail(at, "the tokens of one grammar come from one lexer: these come from `%s` and `%s`", a.lexer, b.lexer)
	}
	return cmp.Or(a.lexer, b.lexer)
}

// either types a choice, refusing two branches the next token cannot tell apart.
func (g *grammarChecker) either(at *node, a, b grammarType) grammarType {
	if both := overlap(a.first, b.first); both != "" {
		g.fail(at, "two choices here can both start with %s, so the next token cannot tell which to take; factor out what they share, as in `a.then(choice(b, c), ...)`", both)
	}
	if a.null && b.null {
		g.fail(at, "two choices here can both be empty: when nothing matches, which one is meant is not clear")
	}
	return grammarType{null: a.null || b.null, first: tokens(a.first, b.first), flast: tokens(a.flast, b.flast), lexer: g.lexer(at, a, b)}
}

// repeated types a repetition, refusing one that could loop forever or not know when to stop.
func (g *grammarChecker) repeated(at *node, a grammarType) grammarType {
	if a.null {
		g.fail(at, "what is repeated here can be empty, so the repetition would never end")
	}
	if both := overlap(a.flast, a.first); both != "" {
		g.fail(at, "where one item of this repetition ends and the next begins is not clear: an item could go on with %s, which also starts an item", both)
	}
	if a.bottom() {
		return grammarType{null: true, lexer: a.lexer}
	}
	return grammarType{null: true, first: a.first, flast: tokens(a.flast, a.first), lexer: a.lexer}
}

// after is the scope of what follows a: once a has taken a token, a recursive name may be used.
func (s grammarScope) after(a grammarType) grammarScope {
	if !a.null {
		s.unguarded = nil
	}
	return s
}

// analyse computes the grammar type of an expression.
func (g *grammarChecker) analyse(n *node, s grammarScope) grammarType {
	// C12: never poison `g.seen` during quiet fixpoint rounds, or nested ambiguous choices
	// inside `.map(...)` callbacks will be silently skipped on the real diagnostic pass!
	if !g.quiet {
		g.seen[n] = true
	}
	switch n.kind {
	case kParen:
		return g.analyse(n.kids[0], s)
	case kIdentifier:
		if a, ok := s.passed[n.text]; ok {
			at := a.s
			if !s.unguarded[sinceCall] {
				at.unguarded = nil
			}
			return g.analyse(a.n, at)
		}
		if t, ok := s.bound[n.text]; ok {
			if s.unguarded[n.text] {
				return g.fail(n, "`%s` is used here before any token has been taken: this is left recursion, which would never end; repeat with `many` or `chainLeft` instead", n.text)
			}
			return t
		}
		if value, ok := g.consts[n.text]; ok && value.kind != kArrowFn {
			return g.constant(n, n.text)
		}
	case kCall:
		return g.call(n, s)
	}
	return g.fail(n, "the compiler checks a grammar it can see: write it with the combinators here, or name a top-level grammar")
}

// call types a combinator call such as `then`, `choice` or `many`.
func (g *grammarChecker) call(n *node, s grammarScope) grammarType {
	callee, args := n.kids[0], callArgs(n)
	for _, a := range args {
		if a.kind == kArrowFn && !(callee.kind == kIdentifier && callee.text == "recursive") {
			g.walk(a)
		}
	}
	if callee.kind == kPropAccess {
		receiver, method := callee.kids[0], callee.kids[1].text
		switch {
		case method == "map" && len(args) == 1:
			return g.analyse(receiver, s)
		case method == "then" && len(args) == 2:
			a := g.analyse(receiver, s)
			return g.sequence(n, a, g.analyse(args[0], s.after(a)))
		case method == "token" && len(args) == 1:
			lexer := g.consts[receiver.text]
			if receiver.kind != kIdentifier || lexer == nil || lexer.kind != kCall || lexer.kids[0].text != "lexer" {
				return g.fail(receiver, "tokens are taken from a lexer named at the top level: const L = lexer({ ... })")
			}
			kind := args[0]
			if kind.kind != kString && kind.kind != kPlainText {
				return g.fail(kind, "name the kind of token as a literal")
			}
			return grammarType{first: map[string]bool{kind.text: true}, lexer: receiver.text}
		}
		return g.fail(n, "the compiler cannot see the grammar `%s` makes", method)
	}
	if value, ok := g.consts[callee.text]; ok {
		return g.helper(n, value, args, s)
	}
	if callee.kind != kIdentifier || !grammarBuilders[callee.text] {
		return g.fail(n, "the compiler checks a grammar it can see: write it with the combinators here, or name a top-level grammar")
	}
	part := func(i int, in grammarScope) grammarType {
		if i >= len(args) {
			return grammarType{}
		}
		return g.analyse(args[i], in)
	}
	empty := grammarType{null: true}
	switch callee.text {
	case "always":
		return empty
	case "choice":
		total := part(0, s)
		for i := 1; i < len(args); i++ {
			total = g.either(args[i], total, part(i, s))
		}
		return total
	case "optional":
		return g.either(n, part(0, s), empty)
	case "many":
		return g.repeated(n, part(0, s))
	case "many1":
		a := part(0, s)
		return g.sequence(n, a, g.repeated(n, a))
	case "sepBy", "sepBy1":
		item := part(0, s)
		separator := part(1, s.after(item))
		one := g.sequence(n, item, g.repeated(n, g.sequence(n, separator, item)))
		if callee.text == "sepBy" {
			return g.either(n, one, empty)
		}
		return one
	case "enclosed":
		open := part(0, s)
		inner := part(1, s.after(open))
		both := g.sequence(n, open, inner)
		return g.sequence(n, both, part(2, s.after(both)))
	case "chainLeft":
		item := part(0, s)
		operator := part(1, s.after(item))
		return g.sequence(n, item, g.repeated(n, g.sequence(n, operator, item)))
	case "recursive":
		return g.fixpoint(n, args, s)
	}
	return grammarType{}
}

// fixpoint settles the type of `recursive((self) => body)`: from "matches nothing", the body
// is typed again with what was found, until that no longer changes.
func (g *grammarChecker) fixpoint(n *node, args []*node, s grammarScope) grammarType {
	if len(args) != 1 {
		return g.fail(n, "write `recursive((self) => ...)`, with one grammar as the body")
	}
	arg := unparen(args[0])
	if arg.kind != kArrowFn || len(parts(arg).params) != 1 || parts(arg).body.kind == kBlock {
		return g.fail(n, "write `recursive((self) => ...)`, with one grammar as the body")
	}
	p := parts(arg)
	name := p.params[0].kids[0].text
	inner := func(t grammarType) grammarScope {
		bound := maps.Clone(s.bound)
		if bound == nil {
			bound = map[string]grammarType{}
		}
		unguarded := tokens(s.unguarded)
		bound[name], unguarded[name] = t, true
		return grammarScope{bound, s.passed, unguarded}
	}
	var t grammarType
	quiet := g.quiet
	g.quiet = true
	for range 100 {
		next := g.analyse(p.body, inner(t))
		if next.equal(t) && next.lexer == t.lexer {
			break
		}
		t = next
	}
	g.quiet = quiet
	if t.bottom() {
		g.fail(n, "this grammar can never finish: every way through it uses `%s` again, so give it one that does not", name)
		return t
	}
	g.analyse(p.body, inner(t)) // once more, to say what is wrong
	return t
}

// helper is a top-level function whose body is a grammar, typed for the arguments given.
func (g *grammarChecker) helper(n, fn *node, args []*node, s grammarScope) grammarType {
	if fn.kind != kArrowFn || parts(fn).body.kind == kBlock {
		return g.fail(n, "a function that makes a grammar is one expression: `(item: Grammar<A>): Grammar<B> => ...`")
	}
	if g.depth > 20 {
		return g.fail(n, "a function that makes a grammar cannot call itself: use `recursive`")
	}
	p := parts(fn)
	passed := map[string]grammarArgument{}
	for i, param := range p.params {
		if i < len(args) && g.isGrammar(args[i]) {
			passed[param.kids[0].text] = grammarArgument{args[i], s}
		}
	}
	g.depth++
	defer func() { g.depth-- }()
	unguarded := tokens(s.unguarded)
	unguarded[sinceCall] = true
	return g.analyse(p.body, grammarScope{passed: passed, unguarded: unguarded})
}

// combinator writes a call of the library that makes a grammar.
func (e *emitter) combinator(n *node, name string, args []*node, want *Type) (string, *Type) {
	t := e.checked(n)
	if t.K != tGrammar && want != nil && want.K == tGrammar {
		t = want
	}
	if t.K != tGrammar {
		return e.fail(n, "write what the grammar gives: `const g: Grammar<...> = ...`")
	}
	var code []string
	for i, a := range args {
		var w *Type
		switch {
		case name == "always":
			w = t.elem()
		case name == "optional" && t.elem().K == tOption:
			w = of(tGrammar, t.elem().elem())
		case (name == "many" || name == "many1" || name == "sepBy" || name == "sepBy1") && i == 0 && t.elem().K == tList:
			w = of(tGrammar, t.elem().elem())
		case name == "choice" || name == "chainLeft" && i == 0 || name == "enclosed" && i == 1:
			w = t
		case name == "recursive":
			w = &Type{K: tFunc, Args: []*Type{t}, Ret: t}
		}
		if a.kind == kArrowFn {
			fn, _ := e.lambda(a, w.Args, w.Ret)
			code = append(code, fn)
			continue
		}
		value, got := e.expr(a, w)
		if w != nil {
			value = e.coerce(value, got, w)
		}
		code = append(code, value)
	}
	return "rt." + exported(name) + "(" + strings.Join(code, ", ") + ")", t
}

// grammarMethod writes `map`, `then` and `parse`.
func (e *emitter) grammarMethod(n *node, recv string, t *Type, name string, args []*node) (string, *Type) {
	out := e.checked(n)
	switch name {
	case "map":
		var ret *Type
		if out.K == tGrammar && out.elem().known() {
			ret = out.elem()
		}
		fn, ft := e.lambda(args[0], []*Type{t.elem()}, ret)
		return recv + ".Map(" + fn + ")", of(tGrammar, ft.Ret)
	case "then":
		next, nt := e.expr(args[0], nil)
		var ret *Type
		if out.K == tGrammar && out.elem().known() {
			ret = out.elem()
		}
		fn, ft := e.lambda(args[1], []*Type{t.elem(), nt.elem()}, ret)
		return recv + ".Then(" + next + ", " + fn + ")", of(tGrammar, ft.Ret)
	case "parse":
		return recv + ".Parse(" + e.args(args, simple(tString)) + ")", of(tResult, t.elem())
	}
	return e.fail(n, "no grammar method `%s`", name)
}
