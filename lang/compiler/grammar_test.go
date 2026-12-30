package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"lang/rt"
)

// gx is a random grammar, held once as data and made into both what the checker reads and
// what runs.
type gx struct {
	op    string
	token string
	kids  []*gx
}

func randomGrammar(r *rand.Rand, depth int, selves int) *gx {
	leaf := func() *gx {
		if selves > 0 && r.IntN(3) == 0 {
			return &gx{op: "self"}
		}
		if r.IntN(8) == 0 {
			return &gx{op: "always"}
		}
		return &gx{op: "token", token: string("abc"[r.IntN(3)])}
	}
	if depth > 3 {
		return leaf()
	}
	sub := func() *gx { return randomGrammar(r, depth+1, selves) }
	switch r.IntN(12) {
	case 0, 1:
		return &gx{op: "then", kids: []*gx{sub(), sub()}}
	case 2, 3:
		return &gx{op: "choice", kids: []*gx{sub(), sub()}}
	case 4:
		return &gx{op: "many", kids: []*gx{sub()}}
	case 5:
		return &gx{op: "optional", kids: []*gx{sub()}}
	case 6:
		return &gx{op: "many1", kids: []*gx{sub()}}
	case 7:
		return &gx{op: "sepBy", kids: []*gx{sub(), sub()}}
	case 8:
		return &gx{op: "enclosed", kids: []*gx{sub(), sub(), sub()}}
	case 9:
		return &gx{op: "chainLeft", kids: []*gx{sub(), sub()}}
	case 10:
		if selves == 0 {
			return &gx{op: "recursive", kids: []*gx{randomGrammar(r, depth+1, 1)}}
		}
	}
	return leaf()
}

func word(name string) *node { return &node{kind: kIdentifier, text: name} }
func call(callee *node, args ...*node) *node {
	n := &node{kind: kCall, kids: append([]*node{callee}, args...)}
	for _, k := range n.kids {
		k.parent = n
	}
	return n
}
func method(recv *node, name string) *node {
	return &node{kind: kPropAccess, kids: []*node{recv, word(name)}}
}

// tree is the grammar as the parser of the source would give it to the checker.
func (g *gx) tree() *node {
	switch g.op {
	case "token":
		return call(method(word("L"), "token"), &node{kind: kString, text: g.token})
	case "self":
		return word("self")
	case "then":
		return call(method(g.kids[0].tree(), "then"), g.kids[1].tree(), word("join"))
	case "recursive":
		param := &node{kind: kParameter, kids: []*node{word("self")}}
		return call(word("recursive"), &node{kind: kArrowFn, kids: []*node{param, {kind: kArrow}, g.kids[0].tree()}})
	}
	var args []*node
	for _, k := range g.kids {
		args = append(args, k.tree())
	}
	return call(word(g.op), args...)
}

func (g *gx) String() string {
	if g.op == "token" {
		return g.token
	}
	var parts []string
	for _, k := range g.kids {
		parts = append(parts, k.String())
	}
	return g.op + "(" + strings.Join(parts, ", ") + ")"
}

func (g *gx) run(lexer rt.Lexer, self *rt.Grammar[int]) rt.Grammar[int] {
	zero := func(int, int) int { return 0 }
	sub := func(i int) rt.Grammar[int] { return g.kids[i].run(lexer, self) }
	drop := func(l rt.List[int]) int { return 0 }
	switch g.op {
	case "token":
		return lexer.Token(g.token).Map(func(rt.Lexeme) int { return 0 })
	case "always":
		return rt.Always(0)
	case "self":
		return *self
	case "then":
		return sub(0).Then(sub(1), zero)
	case "choice":
		return rt.Choice(sub(0), sub(1))
	case "many":
		return rt.Many(sub(0)).Map(drop)
	case "many1":
		return rt.Many1(sub(0)).Map(drop)
	case "sepBy":
		return rt.SepBy(sub(0), sub(1)).Map(drop)
	case "optional":
		return rt.Optional(sub(0)).Map(func(rt.Option[int]) int { return 0 })
	case "enclosed":
		return rt.Enclosed(sub(0), sub(1), sub(2))
	case "chainLeft":
		operator := sub(1).Map(func(int) func(int, int) int { return zero })
		return rt.ChainLeft(sub(0), operator)
	}
	return rt.Recursive(func(me rt.Grammar[int]) rt.Grammar[int] { return g.kids[0].run(lexer, &me) })
}

// count is the number of ways text[i:j] is derived, up to 2.
type counter struct {
	text string
	memo map[string]int
}

func (c *counter) count(g, self *gx, i, j int) int {
	key := fmt.Sprintf("%p %p %d %d", g, self, i, j)
	if n, ok := c.memo[key]; ok {
		return n
	}
	c.memo[key] = 0 // a cycle that takes nothing derives nothing new
	two := func(n int) int { return min(n, 2) }
	concat := func(a, b func(i, j int) int, i, j int) (n int) {
		for m := i; m <= j; m++ {
			if x := a(i, m); x > 0 {
				n = two(n + x*b(m, j))
			}
		}
		return n
	}
	of := func(k *gx) func(int, int) int { return func(i, j int) int { return c.count(k, self, i, j) } }
	empty := func(i, j int) int {
		if i == j {
			return 1
		}
		return 0
	}
	// star(x) over i..j: nothing, or one x that takes something and more
	var star func(x func(int, int) int, i, j int) int
	star = func(x func(int, int) int, i, j int) int {
		n := empty(i, j)
		for m := i + 1; m <= j; m++ {
			if first := x(i, m); first > 0 {
				n = two(n + first*star(x, m, j))
			}
		}
		return n
	}
	pair := func(a, b func(int, int) int) func(int, int) int {
		return func(i, j int) int { return concat(a, b, i, j) }
	}
	repeat := func(x func(int, int) int) func(int, int) int {
		return func(i, j int) int { return star(x, i, j) }
	}
	var n int
	switch g.op {
	case "token":
		if j == i+1 && string(c.text[i]) == g.token {
			n = 1
		}
	case "always":
		n = empty(i, j)
	case "self":
		n = c.count(self.kids[0], self, i, j)
	case "recursive":
		n = c.count(g.kids[0], g, i, j)
	case "then":
		n = concat(of(g.kids[0]), of(g.kids[1]), i, j)
	case "choice":
		n = two(of(g.kids[0])(i, j) + of(g.kids[1])(i, j))
	case "many":
		n = star(of(g.kids[0]), i, j)
	case "many1":
		n = concat(of(g.kids[0]), repeat(of(g.kids[0])), i, j)
	case "optional":
		n = two(of(g.kids[0])(i, j) + empty(i, j))
	case "sepBy":
		x, s := of(g.kids[0]), of(g.kids[1])
		n = two(empty(i, j) + concat(x, repeat(pair(s, x)), i, j))
	case "chainLeft":
		x, s := of(g.kids[0]), of(g.kids[1])
		n = concat(x, repeat(pair(s, x)), i, j)
	case "enclosed":
		n = concat(pair(of(g.kids[0]), of(g.kids[1])), of(g.kids[2]), i, j)
	}
	c.memo[key] = n
	return n
}

func texts(upTo int) (out []string) {
	out = []string{""}
	for from, n := 0, 0; n < upTo; n++ {
		end := len(out)
		for _, s := range out[from:end] {
			out = append(out, s+"a", s+"b", s+"c")
		}
		from = end
	}
	return out
}

func TestGrammarsAgainstEveryDerivation(t *testing.T) {
	table := newRxTable()
	var rules []*rx
	for _, p := range []string{"a", "b", "c"} {
		r, err := table.compile(p)
		if err != nil {
			t.Fatal(err)
		}
		rules = append(rules, r)
	}
	a, err := table.build(rules)
	if err != nil {
		t.Fatal(err)
	}
	lexer := rt.NewLexer(a.bounds, a.next, a.accept, []string{"a", "b", "c"}, make([]bool, 3))
	inputs := texts(6)
	r := rand.New(rand.NewPCG(3, 4))
	accepted, recursive, tried := 0, 0, 0
	for accepted < 3000 {
		tried++
		g := randomGrammar(r, 0, 0)
		lexerCall := call(word("lexer"))
		checker := &grammarChecker{c: &ruleChecker{program: &program{}}, consts: map[string]*node{"L": lexerCall},
			memo: map[string]*grammarType{}, visiting: map[string]bool{}, seen: map[*node]bool{}}
		checker.analyse(g.tree(), grammarScope{})
		if checker.refused {
			continue
		}
		accepted++
		if strings.Contains(g.String(), "recursive(") {
			recursive++
		}
		parser := g.run(lexer, nil)
		for _, text := range inputs {
			c := &counter{text: text, memo: map[string]int{}}
			ways := c.count(g, nil, 0, len(text))
			if ways > 1 {
				t.Fatalf("accepted, but %q has two readings in %s", text, g)
			}
			if got := !parser.Parse(text).IsErr; got != (ways == 1) {
				t.Fatalf("%s on %q: the parser says %v, the grammar has %d derivations", g, text, got, ways)
			}
		}
	}
	t.Logf("%d of %d random grammars accepted, %d of them recursive", accepted, tried, recursive)
}
