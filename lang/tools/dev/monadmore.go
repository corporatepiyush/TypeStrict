// More of the sweep over kinds and monads (see monadcases.go): kinds over types that hold
// themselves, two kinds in one program, functions over `Functor` and over lists of a kind's
// values, effects around them, imports through two files, and kinds that only `map`.
package main

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"strconv"
	"strings"
)

type branching struct {
	leaf        int
	left, right *branching
}

func graft(t *branching, f func(int) any) *branching {
	if t.left == nil {
		return f(t.leaf).(*branching)
	}
	return &branching{left: graft(t.left, f), right: graft(t.right, f)}
}

func shownTree(t *branching) string {
	if t.left == nil {
		return strconv.Itoa(t.leaf)
	}
	return "(" + shownTree(t.left) + " " + shownTree(t.right) + ")"
}

// recursiveShapes are monads over types that hold themselves.
var recursiveShapes = []shape{
	{"tree", "Tree<%s>", `type Tree<A> = { readonly tag: "leaf"; readonly value: A } | { readonly tag: "node"; readonly left: Tree<A>; readonly right: Tree<A> };
interface MKind extends OwnKind { readonly out: Tree<this["arg"]> }
const graft = <A, B>(t: Tree<A>, f: (a: A) => Tree<B>): Tree<B> =>
  match(t, { leaf: (l) => f(l.value), node: (n) => ({ tag: "node", left: graft(n.left, f), right: graft(n.right, f) }) });
const m: Monad<MKind> = {
  map: (t, f) => graft(t, (a) => ({ tag: "leaf", value: f(a) })),
  pure: (value) => ({ tag: "leaf", value }),
  andThen: (t, f) => graft(t, f),
};
const prim = (n: Int): Tree<Int> => ({ tag: "node", left: { tag: "leaf", value: n }, right: { tag: "leaf", value: n + 1 } });
const observe = (t: Tree<Int>): string =>
  match(t, { leaf: (l) => l.value.show(), node: (n) => "(" + observe(n.left) + " " + observe(n.right) + ")" });
`, meaning{
		pure: func(v int) any { return &branching{leaf: v} },
		bind: func(t any, f func(int) any) any { return graft(t.(*branching), f) },
		prim: func(n int) any {
			return &branching{left: &branching{leaf: n}, right: &branching{leaf: n + 1}}
		},
		observe: func(t any) string { return shownTree(t.(*branching)) },
	}},
	{"chain", "Chain<%s>", `type Chain<A> = { readonly tag: "end"; readonly value: A } | { readonly tag: "say"; readonly word: Int; readonly next: Chain<A> };
interface MKind extends OwnKind { readonly out: Chain<this["arg"]> }
const chained = <A, B>(c: Chain<A>, f: (a: A) => Chain<B>): Chain<B> =>
  match(c, { end: (e) => f(e.value), say: (s) => ({ tag: "say", word: s.word, next: chained(s.next, f) }) });
const m: Monad<MKind> = {
  map: (c, f) => chained(c, (a) => ({ tag: "end", value: f(a) })),
  pure: (value) => ({ tag: "end", value }),
  andThen: (c, f) => chained(c, f),
};
const prim = (n: Int): Chain<Int> => ({ tag: "say", word: n, next: { tag: "end", value: n } });
const observe = (c: Chain<Int>): string =>
  match(c, { end: (e) => e.value.show(), say: (s) => s.word.show() + "." + observe(s.next) });
`, meaning{
		pure: func(v int) any { return logged{v: v} },
		bind: func(m any, f func(int) any) any {
			w := m.(logged)
			r := f(w.v).(logged)
			return logged{r.v, append(append([]string{}, w.log...), r.log...)}
		},
		prim: func(n int) any { return logged{n, []string{strconv.Itoa(n)}} },
		observe: func(m any) string {
			w := m.(logged)
			return strings.Join(append(append([]string{}, w.log...), strconv.Itoa(w.v)), ".")
		},
	}},
}

func init() {
	shapes = append(shapes, recursiveShapes...)
	ways = append(ways, "pair", "composed", "functor", "effects", "layered")
}

// renamed gives a second monad's declarations names of their own beside the first's.
func renamed(text string) string {
	for _, pair := range [][2]string{{"m", "q"}, {"prim", "prim2"}, {"observe", "observe2"}, {"MKind", "NKind"}, {"graft", "graft2"}, {"chained", "chained2"}} {
		text = regexp.MustCompile(`\b`+pair[0]+`\b`).ReplaceAllString(text, pair[1])
	}
	return text
}

const overItems = `const sequence = <F extends Kind>(d: Monad<F>, items: List<Apply<F, Int>>): Apply<F, Int> =>
  items.fold<Apply<F, Int>>(d.pure(0), (acc, item) => d.andThen(acc, (t) => d.map(item, (x) => t + x)));
const repeated = <F extends Kind>(d: Monad<F>, v: Apply<F, Int>): Apply<F, Int> => sequence(d, list(v, v));
`

// sequenced is what `sequence` means.
func sequenced(s meaning, items []any) any {
	total := s.pure(0)
	for _, item := range items {
		before := total
		total = s.bind(before, func(t int) any {
			return s.bind(item, func(x int) any { return s.pure(t + x) })
		})
	}
	return total
}

// composeMore writes the further ways of using a monad.
func composeMore(sh shape, way string, seed uint64) writtenCase {
	r := rand.New(rand.NewPCG(seed, uint64(len(sh.name)*31+len(way))))
	of := func(a string) string { return fmt.Sprintf(sh.of, a) }
	effect := func(n int) string { return fmt.Sprintf("prim(%d)", n) }
	mean := func(s meaning, n int) any { return s.prim(n) }
	count := 2 + r.IntN(2)
	head := "type Rec = { readonly a: Int; readonly b: string };\n" + sh.decls
	var program strings.Builder
	var output string
	var b doBlock
	finish := func(said ...string) writtenCase {
		if strings.Contains(program.String(), "twice(") {
			head += twiceOver
		}
		if len(said) > 0 {
			fmt.Fprintf(&program, "export const main: Main = print(%s);\n", strings.Join(said, ", "))
		}
		return writtenCase{files: map[string]string{"main": public(head) + program.String()}, output: output + "\n"}
	}
	switch way {
	case "pair": // two monads of the program's own at once, one function written for both
		var other shape
		for i := 0; ; i++ {
			other = shapes[(int(seed)*3+len(sh.name)+i)%len(shapes)]
			if other.name != sh.name {
				break
			}
		}
		var second doBlock
		otherText, otherMeant := second.body(r, count, "2", "bind", "q", func(n int) string { return fmt.Sprintf("prim2(%d)", n) }, func(s meaning, n int) any { return s.prim(n) }, false)
		head += renamed(other.decls)
		if strings.Contains(otherText, "twice(") {
			head += twiceOver
		}
		seen := other.observe(otherMeant(other.meaning, 2))
		fmt.Fprintf(&program, "const other: %s = Do(q, function* (bind) {\n%s\n});\n", fmt.Sprintf(other.of, "Int"), otherText)
		text, meant := b.body(r, count, "observe2(other).length()", "bind", "m", effect, mean, false)
		fmt.Fprintf(&program, "const result: %s = Do(m, function* (bind) {\n%s\n});\n", of("Int"), text)
		program.WriteString(overItems)
		output = strings.Join([]string{
			sh.observe(meant(sh.meaning, len(seen))), seen,
			sh.observe(sequenced(sh.meaning, []any{sh.prim(4), sh.prim(4)})),
			other.observe(sequenced(other.meaning, []any{other.prim(4), other.prim(4)})),
		}, " ")
		if strings.Contains(head, "const twice") {
			c := finish("observe(result)", "observe2(other)", "observe(repeated(m, prim(4)))", "observe2(repeated(q, prim2(4)))")
			c.files["main"] = strings.Replace(c.files["main"], "export "+twiceOver+"export "+twiceOver, "export "+twiceOver, 1)
			return c
		}
		return finish("observe(result)", "observe2(other)", "observe(repeated(m, prim(4)))", "observe2(repeated(q, prim2(4)))")
	case "composed": // the kind's values held in a record and lists, through two layers of functions
		x, y, z := 1+r.IntN(5), 1+r.IntN(5), 1+r.IntN(5)
		fmt.Fprintf(&program, "type Holder = { readonly first: %s; readonly rest: List<%s> };\n", of("Int"), of("Int"))
		program.WriteString(overItems)
		fmt.Fprintf(&program, "const held: Holder = { first: prim(%d), rest: list(prim(%d), m.pure(%d)) };\n", x, y, z)
		rest := []any{sh.prim(y), sh.pure(z), sh.prim(x)}
		option := failing(1000, "")
		output = sh.observe(sequenced(sh.meaning, rest)) + " " + sh.observe(sequenced(sh.meaning, []any{sh.prim(x), sh.prim(x)})) + " " +
			option.observe(sequenced(option, []any{option.pure(3), option.pure(3)}))
		return finish("observe(sequence(m, held.rest.concat(list(held.first))))", "observe(repeated(m, held.first))", "repeated(optionMonad, some(3)).orElse(0)")
	case "functor": // functions that only map, given the monad and two of the library's
		x, y := 1+r.IntN(5), 1+r.IntN(5)
		program.WriteString("const doubled = <F extends Kind>(f: Functor<F>, v: Apply<F, Int>): Apply<F, Int> => f.map(v, (x) => x * 2);\n" +
			"const worded = <F extends Kind>(f: Functor<F>, v: Apply<F, Int>): Apply<F, string> => f.map(v, (x) => \"n-\" + x.show());\n")
		mapped := func(v any, f func(int) int) any { return sh.bind(v, func(a int) any { return sh.pure(f(a)) }) }
		output = sh.observe(mapped(sh.prim(x), func(a int) int { return a * 2 })) + " " +
			sh.observe(mapped(mapped(sh.prim(y), func(a int) int { return a }), func(a int) int { return len(strconv.Itoa(a)) + 2 })) + " 4 6"
		return finish(fmt.Sprintf("observe(doubled(m, prim(%d)))", x), fmt.Sprintf("observe(m.map(worded(m, prim(%d)), (s) => s.length()))", y),
			"doubled(optionMonad, some(2)).orElse(0)", "doubled(listMonad, list(1, 2)).sum()")
	case "effects": // the monad's values made and read among tasks, transactions and output
		text, meant := b.body(r, count, "k", "bind", "m", effect, mean, false)
		fmt.Fprintf(&program, "const calc = (k: Int): %s => Do(m, function* (bind) {\n%s\n});\n", of("Int"), text)
		program.WriteString(`export const main: Main = Do(function* () {
  const cell = yield* atomically(ref(0));
  const seen = yield* parallel(list(1, 4, 6), (k) => pure(observe(calc(k))));
  yield* atomically(cell.update((n) => n + seen.len()));
  ignore(yield* forEach(seen, (s) => print(s)));
  const held = prim(2);
  yield* scoped((scope) => Do(function* () {
    const fiber = yield* scope.fork(pure(observe(m.andThen(held, (x) => m.pure(x + 1)))));
    const got = yield* fiber.join();
    yield* print(got);
    return unit;
  }));
  const counted = yield* atomically(cell.read());
  return yield* print(counted);
});
`)
		var lines []string
		for _, k := range []int{1, 4, 6} {
			lines = append(lines, sh.observe(meant(sh.meaning, k)))
		}
		lines = append(lines, sh.observe(sh.bind(sh.prim(2), func(a int) any { return sh.pure(a + 1) })), "3")
		output = strings.Join(lines, "\n")
		return finish()
	case "layered": // the kind in one file, what is written with it in a second, the program in a third
		text, meant := b.body(r, count, "k", "bind", "m", effect, mean, false)
		names := []string{"m", "observe"}
		if strings.Contains(text, "prim(") {
			names = append(names, "prim")
		}
		if name, _, _ := strings.Cut(sh.of, "<"); strings.Contains(head, "type "+name+"<") {
			names = append(names, name)
		}
		if strings.Contains(text, "twice(") {
			head += twiceOver
			names = append(names, "twice")
		}
		if strings.Contains(text, "Rec") {
			names = append(names, "Rec")
		}
		more := fmt.Sprintf("import { %s } from \"./@base\";\nexport const calc = (k: Int): %s => Do(m, function* (bind) {\n%s\n});\n", strings.Join(names, ", "), of("Int"), text)
		if !strings.Contains(more, "observe(") {
			more = strings.Replace(more, "observe, ", "", 1)
			more = strings.Replace(more, ", observe ", " ", 1)
		}
		main := "import { calc } from \"./lib/@more\";\nimport { observe } from \"./lib/@base\";\nexport const main: Main = print(observe(calc(3)), observe(calc(8)));\n"
		return writtenCase{files: map[string]string{"main": main, "base": public(head), "more": more}, output: sh.observe(meant(sh.meaning, 3)) + " " + sh.observe(meant(sh.meaning, 8)) + "\n"}
	}
	panic("no such way: " + way)
}

// onlyMaps are kinds with `map` alone: a functor, its observer, and how one of its values made
// from an integer prints after each integer has been put through a function.
var onlyMaps = []struct {
	name, of, decls string
	shown           func(n int, f func(int) int) string
}{
	{"both", "Both<%s>", `type Both<A> = { readonly left: A; readonly right: A };
interface MKind extends OwnKind { readonly out: Both<this["arg"]> }
const m: Functor<MKind> = { map: (p, f) => ({ left: f(p.left), right: f(p.right) }) };
const made = (n: Int): Both<Int> => ({ left: n, right: n + 1 });
const observe = (p: Both<Int>): string => p.left.show() + "," + p.right.show();
`, func(n int, f func(int) int) string { return fmt.Sprintf("%d,%d", f(n), f(n+1)) }},
	{"labelled", "Labelled<%s>", `type Labelled<A> = { readonly name: string; readonly value: A };
interface MKind extends OwnKind { readonly out: Labelled<this["arg"]> }
const m: Functor<MKind> = { map: (t, f) => ({ name: t.name, value: f(t.value) }) };
const made = (n: Int): Labelled<Int> => ({ name: "t", value: n });
const observe = (t: Labelled<Int>): string => t.name + t.value.show();
`, func(n int, f func(int) int) string { return "t" + strconv.Itoa(f(n)) }},
	{"rose", "Rose<%s>", `type Rose<A> = { readonly value: A; readonly children: List<Rose<A>> };
interface MKind extends OwnKind { readonly out: Rose<this["arg"]> }
const grown = <A, B>(r: Rose<A>, f: (a: A) => B): Rose<B> => ({ value: f(r.value), children: r.children.map((c) => grown(c, f)) });
const m: Functor<MKind> = { map: (r, f) => grown(r, f) };
const made = (n: Int): Rose<Int> => ({ value: n, children: list({ value: n + 1, children: list() }, { value: n + 2, children: list() }) });
const observe = (r: Rose<Int>): string => r.value.show() + "[" + join(r.children.map((c) => observe(c)), " ") + "]";
`, func(n int, f func(int) int) string { return fmt.Sprintf("%d[%d[] %d[]]", f(n), f(n+1), f(n+2)) }},
	{"fallen", "Fallen<%s>", `type Fallen<A> = { readonly tag: "lost" } | { readonly tag: "kept"; readonly value: A };
interface MKind extends OwnKind { readonly out: Fallen<this["arg"]> }
const m: Functor<MKind> = {
  map: (x, f) => match(x, { lost: () => ({ tag: "lost" }), kept: (k) => ({ tag: "kept", value: f(k.value) }) }),
};
const made = (n: Int): Fallen<Int> => ({ tag: "kept", value: n });
const observe = (x: Fallen<Int>): string => match(x, { lost: () => "lost", kept: (k) => k.value.show() });
`, func(n int, f func(int) int) string { return strconv.Itoa(f(n)) }},
}

// mapping writes a program that uses a kind with `map` alone, directly and through functions.
func mapping(at, round int) writtenCase {
	k := onlyMaps[at]
	n := 2 + round*3
	twice := func(x int) int { return x * 2 }
	more := func(x int) int { return x*2 + round }
	program := public(k.decls) + fmt.Sprintf(`const doubled = <F extends Kind>(f: Functor<F>, v: Apply<F, Int>): Apply<F, Int> => f.map(v, (x) => x * 2);
const shifted = <F extends Kind>(f: Functor<F>, v: Apply<F, Int>): Apply<F, Int> => f.map(doubled(f, v), (x) => x + %d);
const direct: %s = m.map(made(%d), (x) => x * 2);
export const main: Main = print(observe(direct), observe(doubled(m, made(%d))), observe(shifted(m, made(%d))));
`, round, fmt.Sprintf(k.of, "Int"), n, n, n)
	return writtenCase{files: map[string]string{"main": program}, output: k.shown(n, twice) + " " + k.shown(n, twice) + " " + k.shown(n, more) + "\n"}
}
