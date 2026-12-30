// Programs over a program's own kinds and monads, in combination: each monad shape, each way of
// using it, each kind of value through its steps. What a program must print is worked out here by
// a model of the monad, not by the compiler under test. A second set breaks one rule each.
package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// meaning is what a monad does, over the integers its programs compute with.
type meaning struct {
	pure    func(v int) any
	bind    func(m any, f func(int) any) any
	prim    func(n int) any // the monad's own effect
	observe func(m any) string
}

// shape is a monad as a program declares it, and what it means.
type shape struct {
	name string
	of   string // the type it gives for an argument, `%s`
	// decls are its types, kind, dictionary `m`, effect `prim` and `observe`
	decls string
	meaning
}

type carried struct {
	v    int
	next int
}

type parsed struct {
	v, rest int
	ok      bool
}

type logged struct {
	v   int
	log []string
}

type maybe struct {
	v  int
	ok bool
}

type answered struct {
	v   int
	err string
}

type costed struct{ v, cost int }

func joined(items []int) string {
	parts := make([]string, len(items))
	for i, x := range items {
		parts[i] = strconv.Itoa(x)
	}
	return strings.Join(parts, ",")
}

// manyMeaning is nondeterminism: every step's rest is run for every value.
func manyMeaning() meaning {
	return meaning{
		pure: func(v int) any { return []int{v} },
		bind: func(m any, f func(int) any) any {
			var out []int
			for _, x := range m.([]int) {
				out = append(out, f(x).([]int)...)
			}
			return out
		},
		prim:    func(n int) any { return []int{n, n + 1} },
		observe: func(m any) string { return joined(m.([]int)) },
	}
}

// failing is a step that stops at a multiple of `every`, saying so as `none` does.
func failing(every int, none string) meaning {
	return meaning{
		pure: func(v int) any { return maybe{v, true} },
		bind: func(m any, f func(int) any) any {
			if x := m.(maybe); x.ok {
				return f(x.v)
			}
			return m
		},
		prim: func(n int) any { return maybe{n, n%every != 0} },
		observe: func(m any) string {
			if x := m.(maybe); x.ok {
				return strconv.Itoa(x.v)
			}
			return none
		},
	}
}

var shapes = []shape{
	{"state", "State<%s>", `type State<A> = { readonly run: (s: Int) => { readonly value: A; readonly next: Int } };
interface MKind extends OwnKind { readonly out: State<this["arg"]> }
const m: Monad<MKind> = {
  map: (x, f) => ({ run: (s) => { const r = x.run(s); return { value: f(r.value), next: r.next }; } }),
  pure: (value) => ({ run: (s) => ({ value, next: s }) }),
  andThen: (x, f) => ({ run: (s) => { const r = x.run(s); return f(r.value).run(r.next); } }),
};
const prim = (n: Int): State<Int> => ({ run: (s) => ({ value: s + n, next: s + n }) });
const observe = (x: State<Int>): string => { const r = x.run(1); return r.value.show() + "/" + r.next.show(); };
`, meaning{
		pure: func(v int) any { return func(s int) carried { return carried{v, s} } },
		bind: func(m any, f func(int) any) any {
			return func(s int) carried {
				r := m.(func(int) carried)(s)
				return f(r.v).(func(int) carried)(r.next)
			}
		},
		prim:    func(n int) any { return func(s int) carried { return carried{s + n, s + n} } },
		observe: func(m any) string { r := m.(func(int) carried)(1); return fmt.Sprintf("%d/%d", r.v, r.next) },
	}},
	{"parser", "Parser<%s>", `type Step<A> = { readonly value: A; readonly rest: string };
type Parser<A> = (input: string) => Option<Step<A>>;
interface MKind extends OwnKind { readonly out: Parser<this["arg"]> }
const m: Monad<MKind> = {
  map: (p, f) => (input) => p(input).map((s) => ({ value: f(s.value), rest: s.rest })),
  pure: (value) => (input) => some({ value, rest: input }),
  andThen: (p, f) => (input) => p(input).andThen((s) => f(s.value)(s.rest)),
};
const prim = (n: Int): Parser<Int> => (input) =>
  input.startsWith("x") ? some({ value: n, rest: input.slice(1, input.length()) }) : none();
const observe = (p: Parser<Int>): string =>
  match(p("xxxxxxxxxxxx"), { some: (s) => s.value.value.show() + "/" + s.value.rest.length().show(), none: () => "no" });
`, meaning{
		pure: func(v int) any { return func(rest int) parsed { return parsed{v, rest, true} } },
		bind: func(m any, f func(int) any) any {
			return func(rest int) parsed {
				r := m.(func(int) parsed)(rest)
				if !r.ok {
					return r
				}
				return f(r.v).(func(int) parsed)(r.rest)
			}
		},
		prim: func(n int) any { return func(rest int) parsed { return parsed{n, rest - 1, rest > 0} } },
		observe: func(m any) string {
			if r := m.(func(int) parsed)(12); r.ok {
				return fmt.Sprintf("%d/%d", r.v, r.rest)
			}
			return "no"
		},
	}},
	{"journal", "Journal<%s>", `type Journal<A> = { readonly value: A; readonly log: List<string> };
interface MKind extends OwnKind { readonly out: Journal<this["arg"]> }
const m: Monad<MKind> = {
  map: (w, f) => ({ value: f(w.value), log: w.log }),
  pure: (value) => ({ value, log: list() }),
  andThen: (w, f) => { const r = f(w.value); return { value: r.value, log: w.log.concat(r.log) }; },
};
const prim = (n: Int): Journal<Int> => ({ value: n, log: list(n.show()) });
const observe = (w: Journal<Int>): string => w.value.show() + "[" + join(w.log, ",") + "]";
`, meaning{
		pure: func(v int) any { return logged{v: v} },
		bind: func(m any, f func(int) any) any {
			w := m.(logged)
			r := f(w.v).(logged)
			return logged{r.v, append(slices.Clone(w.log), r.log...)}
		},
		prim:    func(n int) any { return logged{n, []string{strconv.Itoa(n)}} },
		observe: func(m any) string { w := m.(logged); return fmt.Sprintf("%d[%s]", w.v, strings.Join(w.log, ",")) },
	}},
	{"env", "Env<%s>", `type Env<A> = (env: Int) => A;
interface MKind extends OwnKind { readonly out: Env<this["arg"]> }
const m: Monad<MKind> = {
  map: (r, f) => (env) => f(r(env)),
  pure: (value) => (env) => value,
  andThen: (r, f) => (env) => f(r(env))(env),
};
const prim = (n: Int): Env<Int> => (env) => env + n;
const observe = (r: Env<Int>): string => r(10).show();
`, meaning{
		pure: func(v int) any { return func(int) int { return v } },
		bind: func(m any, f func(int) any) any {
			return func(env int) int { return f(m.(func(int) int)(env)).(func(int) int)(env) }
		},
		prim:    func(n int) any { return func(env int) int { return env + n } },
		observe: func(m any) string { return strconv.Itoa(m.(func(int) int)(10)) },
	}},
	{"union", "Maybe<%s>", `type Maybe<A> = { readonly tag: "none" } | { readonly tag: "just"; readonly value: A };
interface MKind extends OwnKind { readonly out: Maybe<this["arg"]> }
const m: Monad<MKind> = {
  map: (x, f) => match(x, { none: () => ({ tag: "none" }), just: (j) => ({ tag: "just", value: f(j.value) }) }),
  pure: (value) => ({ tag: "just", value }),
  andThen: (x, f) => match(x, { none: () => ({ tag: "none" }), just: (j) => f(j.value) }),
};
const prim = (n: Int): Maybe<Int> => n % 7 === 0 ? { tag: "none" } : { tag: "just", value: n };
const observe = (x: Maybe<Int>): string => match(x, { none: () => "nothing", just: (j) => j.value.show() });
`, failing(7, "nothing")},
	{"box", "Box<%s>", `type Box<A> = { readonly held: A };
interface MKind extends OwnKind { readonly out: Box<this["arg"]> }
const m: Monad<MKind> = {
  map: (b, f) => ({ held: f(b.held) }),
  pure: (value) => ({ held: value }),
  andThen: (b, f) => f(b.held),
};
const prim = (n: Int): Box<Int> => ({ held: n * 2 });
const observe = (b: Box<Int>): string => b.held.show();
`, meaning{
		pure:    func(v int) any { return v },
		bind:    func(m any, f func(int) any) any { return f(m.(int)) },
		prim:    func(n int) any { return n * 2 },
		observe: func(m any) string { return strconv.Itoa(m.(int)) },
	}},
	{"many", "Many<%s>", `type Many<A> = { readonly items: List<A> };
interface MKind extends OwnKind { readonly out: Many<this["arg"]> }
const m: Monad<MKind> = {
  map: (x, f) => ({ items: x.items.map(f) }),
  pure: (value) => ({ items: list(value) }),
  andThen: (x, f) => ({ items: x.items.flatMap((v) => f(v).items) }),
};
const prim = (n: Int): Many<Int> => ({ items: list(n, n + 1) });
const observe = (x: Many<Int>): string => join(x.items.map((v) => v.show()), ",");
`, manyMeaning()},
	{"result", "Result<%s, string>", `interface MKind extends OwnKind { readonly out: Result<this["arg"], string> }
const m: Monad<MKind> = {
  map: (r, f) => r.map(f),
  pure: (value) => ok(value),
  andThen: (r, f) => r.andThen(f),
};
const prim = (n: Int): Result<Int, string> => n % 11 === 0 ? err("stop") : ok(n);
const observe = (r: Result<Int, string>): string => match(r, { ok: (v) => v.value.show(), err: (e) => e.error });
`, failing(11, "stop")},
	{"option", "Option<%s>", `interface MKind extends OwnKind { readonly out: Option<this["arg"]> }
const m: Monad<MKind> = {
  map: (o, f) => o.map(f),
  pure: (value) => some(value),
  andThen: (o, f) => o.andThen(f),
};
const prim = (n: Int): Option<Int> => n % 5 === 0 ? none() : some(n);
const observe = (o: Option<Int>): string => o.map((v) => v.show()).orElse("none");
`, failing(5, "none")},
	{"list", "List<%s>", `interface MKind extends OwnKind { readonly out: List<this["arg"]> }
const m: Monad<MKind> = {
  map: (x, f) => x.map(f),
  pure: (value) => list(value),
  andThen: (x, f) => x.flatMap(f),
};
const prim = (n: Int): List<Int> => list(n, n + 1);
const observe = (x: List<Int>): string => join(x.map((v) => v.show()), ",");
`, manyMeaning()},
	{"tuple", "Costed<%s>", `type Costed<A> = [A, Int];
interface MKind extends OwnKind { readonly out: Costed<this["arg"]> }
const m: Monad<MKind> = {
  map: (x, f) => [f(x[0]), x[1]],
  pure: (value) => [value, 0],
  andThen: (x, f) => { const y = f(x[0]); return [y[0], x[1] + y[1]]; },
};
const prim = (n: Int): Costed<Int> => [n, 1];
const observe = (x: Costed<Int>): string => x[0].show() + "/" + x[1].show();
`, meaning{
		pure: func(v int) any { return costed{v, 0} },
		bind: func(m any, f func(int) any) any {
			x := m.(costed)
			y := f(x.v).(costed)
			return costed{y.v, x.cost + y.cost}
		},
		prim:    func(n int) any { return costed{n, 1} },
		observe: func(m any) string { x := m.(costed); return fmt.Sprintf("%d/%d", x.v, x.cost) },
	}},
}

// lifted is a kind of value put through a step: its type, how it is written for a seed, how an
// integer comes back out of it, and which integer that is.
type lifted struct {
	typ, write, back string
	is               func(n int) int
}

var values = []lifted{
	{"Int", "%d", "%s", func(n int) int { return n }},
	{"string", `"%d-ab"`, "%s.length()", func(n int) int { return len(strconv.Itoa(n)) + 3 }},
	{"boolean", "%d > 3", "(%s ? 1 : 0)", func(n int) int {
		if n > 3 {
			return 1
		}
		return 0
	}},
	{"Rec", `{ a: %d, b: "r" }`, "%s.a", func(n int) int { return n }},
	{"[Int, string]", `[%d, "t"]`, "%s[0]", func(n int) int { return n }},
	{"List<Int>", "list(%d, 1)", "%s.sum()", func(n int) int { return n + 1 }},
	{"Option<Int>", "some(%d)", "%s.orElse(0)", func(n int) int { return n }},
}

// block is the body of a do-block being written, and what it means.
type doBlock struct {
	lines []string
	// run takes the values of the names bound so far and what follows, and gives the meaning
	steps []func(s meaning, total int, rest func(total int) any) any
	names int
}

func (b *doBlock) name() string { b.names++; return "v" + strconv.Itoa(b.names) }

// step adds one step of a kind chosen by r; `effect` is the text of the monad's effect for an
// integer, and every bound value is added to `total`, which the next line names.
func (b *doBlock) step(r *rand.Rand, bind, dictionary string, effect func(n int) string, mean func(s meaning, n int) any, generic bool) {
	n := 1 + r.IntN(9)
	at := len(b.steps)
	total := fmt.Sprintf("t%d", at)
	next := fmt.Sprintf("t%d", at+1)
	add := func(value string) { b.lines = append(b.lines, fmt.Sprintf("const %s = %s + %s;", next, total, value)) }
	// binding a value that the meaning gives, and adding it on
	bound := func(source string, of func(s meaning) any, written string) {
		name := b.name()
		annotated := name
		if written != "" {
			annotated += ": " + written
		}
		b.lines = append(b.lines, fmt.Sprintf("const %s = yield* %s(%s);", annotated, bind, source))
		add(name)
		b.steps = append(b.steps, func(s meaning, total int, rest func(int) any) any {
			return s.bind(of(s), func(v int) any { return rest(total + v) })
		})
	}
	own := func(s meaning) any { return mean(s, n) }
	switch r.IntN(10) {
	case 0, 1: // a value of some type through `pure`, sometimes with its type written
		v := values[r.IntN(len(values))]
		name := b.name()
		annotated := name
		if r.IntN(2) == 0 {
			annotated += ": " + v.typ
		}
		pure := "pure"
		if strings.HasPrefix(v.typ, "[") {
			pure += "<" + v.typ + ">" // a literal alone is read as a list
		}
		b.lines = append(b.lines, fmt.Sprintf("const %s = yield* %s(%s.%s(%s));", annotated, bind, dictionary, pure, fmt.Sprintf(v.write, n)))
		add(fmt.Sprintf(v.back, name))
		b.steps = append(b.steps, func(s meaning, total int, rest func(int) any) any {
			return s.bind(s.pure(v.is(n)), func(x int) any { return rest(total + x) })
		})
	case 2: // the effect, its value dropped
		b.lines = append(b.lines, fmt.Sprintf("ignore(yield* %s(%s));", bind, effect(n)))
		b.lines = append(b.lines, fmt.Sprintf("const %s = %s;", next, total))
		b.steps = append(b.steps, func(s meaning, total int, rest func(int) any) any {
			return s.bind(mean(s, n), func(int) any { return rest(total) })
		})
	case 3:
		bound(effect(n), own, "")
	case 4:
		bound(fmt.Sprintf("%s.map(%s, (x) => x + %d)", dictionary, effect(n), n), func(s meaning) any {
			return s.bind(mean(s, n), func(x int) any { return s.pure(x + n) })
		}, "Int")
	case 5:
		bound(fmt.Sprintf("%s.andThen(%s, (x) => %s.pure(x * 2))", dictionary, effect(n), dictionary), func(s meaning) any {
			return s.bind(mean(s, n), func(x int) any { return s.pure(x * 2) })
		}, "")
	case 6: // a do-block inside a do-block
		bound(fmt.Sprintf("Do(%s, function* (inner) { const a = yield* inner(%s); const b = yield* inner(%s.pure(a + 1)); return b * 2; })", dictionary, effect(n), dictionary), func(s meaning) any {
			return s.bind(mean(s, n), func(a int) any { return s.pure((a + 1) * 2) })
		}, "")
	case 7: // no step: a constant between them
		add(strconv.Itoa(n))
		b.steps = append(b.steps, func(_ meaning, total int, rest func(int) any) any { return rest(total + n) })
	case 8: // a pair taken apart
		left, right := b.name(), b.name()
		b.lines = append(b.lines, fmt.Sprintf("const [%s, %s] = yield* %s(%s.pure<[Int, string]>([%d, \"pq\"]));", left, right, bind, dictionary, n))
		add(left + " + " + right + ".length()")
		b.steps = append(b.steps, func(s meaning, total int, rest func(int) any) any {
			return s.bind(s.pure(n), func(x int) any { return rest(total + x + 2) })
		})
	case 9: // through a function written for every monad
		if generic {
			bound(effect(n), own, "")
			return
		}
		bound(fmt.Sprintf("twice(%s, %s)", dictionary, effect(n)), func(s meaning) any {
			return s.bind(mean(s, n), func(a int) any {
				return s.bind(mean(s, n), func(b int) any { return s.pure(a + b) })
			})
		}, "")
	}
}

// body writes `count` steps over a starting total and the line that returns, and gives the
// meaning of the block for a starting value.
func (b *doBlock) body(r *rand.Rand, count int, start, bind, dictionary string, effect func(int) string, mean func(meaning, int) any, generic bool) (string, func(meaning, int) any) {
	b.lines = []string{"const t0 = " + start + ";"}
	for range count {
		b.step(r, bind, dictionary, effect, mean, generic)
	}
	last := fmt.Sprintf("t%d", len(b.steps))
	ending := r.IntN(3)
	switch ending {
	case 0:
		b.lines = append(b.lines, "return "+last+";")
	case 1:
		b.lines = append(b.lines, fmt.Sprintf("return yield* %s(%s.pure(%s));", bind, dictionary, last))
	default:
		b.lines = append(b.lines, fmt.Sprintf("return yield* %s(%s.andThen(%s, (x) => %s.pure(x + %s)));", bind, dictionary, effect(3), dictionary, last))
	}
	steps := b.steps
	meant := func(s meaning, value int) any {
		var from func(i, total int) any
		from = func(i, total int) any {
			if i == len(steps) {
				if ending == 2 {
					return s.bind(mean(s, 3), func(x int) any { return s.pure(x + total) })
				}
				return s.pure(total)
			}
			return steps[i](s, total, func(total int) any { return from(i+1, total) })
		}
		return from(0, value)
	}
	return "  " + strings.Join(b.lines, "\n  "), meant
}

const twiceOver = "const twice = <F extends Kind>(d: Monad<F>, x: Apply<F, Int>): Apply<F, Int> => d.andThen(x, (a) => d.map(x, (b) => a + b));\n"

// written is one program: its files by name, the entry first, and what it must print.
type writtenCase struct {
	files  map[string]string
	output string
}

var ways = []string{"constant", "function", "mapped", "recursion", "fold", "generic", "imported"}

// compose writes the program that uses a monad in one way, and what it prints.
func compose(sh shape, way string, seed uint64) writtenCase {
	r := rand.New(rand.NewPCG(seed, uint64(len(sh.name)+len(way))))
	of := func(a string) string { return fmt.Sprintf(sh.of, a) }
	effect := func(n int) string { return fmt.Sprintf("prim(%d)", n) }
	mean := func(s meaning, n int) any { return s.prim(n) }
	count := 2 + r.IntN(3)
	var program, output strings.Builder
	var said []string
	var b doBlock
	head := "type Rec = { readonly a: Int; readonly b: string };\n" + sh.decls
	use := func(text string) bool { return strings.Contains(program.String(), text) }
	switch way {
	case "constant", "imported":
		text, meant := b.body(r, count, "2", "bind", "m", effect, mean, false)
		fmt.Fprintf(&program, "const result: %s = Do(m, function* (bind) {\n%s\n});\n", of("Int"), text)
		said = []string{"observe(result)"}
		output.WriteString(sh.observe(meant(sh.meaning, 2)))
	case "function":
		text, meant := b.body(r, count, "k", "bind", "m", effect, mean, false)
		fmt.Fprintf(&program, "const calc = (k: Int): %s => Do(m, function* (bind) {\n%s\n});\n", of("Int"), text)
		said = []string{"observe(calc(2))", "observe(calc(5))"}
		output.WriteString(sh.observe(meant(sh.meaning, 2)) + " " + sh.observe(meant(sh.meaning, 5)))
	case "mapped":
		text, meant := b.body(r, count, "k", "bind", "m", effect, mean, false)
		fmt.Fprintf(&program, "const calc = (k: Int): %s => Do(m, function* (bind) {\n%s\n});\n", of("Int"), text)
		said = []string{`join(list(1, 4, 6).map((k) => observe(calc(k))), ";")`}
		var parts []string
		for _, k := range []int{1, 4, 6} {
			parts = append(parts, sh.observe(meant(sh.meaning, k)))
		}
		output.WriteString(strings.Join(parts, ";"))
	case "recursion":
		fmt.Fprintf(&program, "const loop = (n: Int, total: Int): %s => n <= 0 ? m.pure(total) : Do(m, function* (bind) {\n  const a = yield* bind(prim(n));\n  return yield* bind(loop(n - 1, total + a));\n});\n", of("Int"))
		var meant func(n, total int) any
		meant = func(n, total int) any {
			if n <= 0 {
				return sh.pure(total)
			}
			return sh.bind(sh.prim(n), func(a int) any { return meant(n-1, total+a) })
		}
		depth := 2 + r.IntN(3)
		said = []string{fmt.Sprintf("observe(loop(%d, 0))", depth)}
		output.WriteString(sh.observe(meant(depth, 0)))
	case "fold":
		fmt.Fprintf(&program, "const result: %s = list(3, 1, 2).fold<%s>(m.pure(0), (acc, k) => m.andThen(acc, (t) => m.map(prim(k), (x) => t * 3 + x)));\n", of("Int"), of("Int"))
		meant := sh.pure(0)
		for _, k := range []int{3, 1, 2} {
			before := meant
			meant = sh.bind(before, func(t int) any {
				return sh.bind(sh.prim(k), func(x int) any { return sh.pure(t*3 + x) })
			})
		}
		said = []string{"observe(result)"}
		output.WriteString(sh.observe(meant))
	case "generic": // one function, at the program's monad and at two of the library's
		text, meant := b.body(r, count, "2", "bind", "d", func(int) string { return "v" }, func(s meaning, _ int) any { return s.prim(4) }, true)
		// what depends on `prim` is written over the value given instead
		fmt.Fprintf(&program, "const work = <F extends Kind>(d: Monad<F>, v: Apply<F, Int>): Apply<F, Int> => Do(d, function* (bind) {\n%s\n});\n", text)
		option := meaning{
			pure: failing(1000, "").pure, bind: failing(1000, "").bind,
			prim: func(int) any { return maybe{4, true} }, observe: func(x any) string { return strconv.Itoa(x.(maybe).v) },
		}
		lists := manyMeaning()
		lists.prim = func(int) any { return []int{4, 7} }
		mine := sh.meaning
		mine.prim = func(int) any { return sh.prim(4) }
		sum := 0
		for _, x := range meant(lists, 2).([]int) {
			sum += x
		}
		said = []string{"observe(work(m, prim(4)))", "work(optionMonad, some(4)).orElse(0)", "work(listMonad, list(4, 7)).sum()"}
		output.WriteString(sh.observe(meant(mine, 2)) + " " + option.observe(meant(option, 2)) + " " + strconv.Itoa(sum))
	default:
		return composeMore(sh, way, seed)
	}
	if use("twice(") {
		head += twiceOver
	}
	fmt.Fprintf(&program, "export const main: Main = print(%s);\n", strings.Join(said, ", "))
	c := writtenCase{output: output.String() + "\n"}
	if way != "imported" {
		// an effect or an observer the program does not use is not declared
		c.files = map[string]string{"main": public(head) + program.String()}
		return c
	}
	library := public(head)
	names := []string{"m", "observe"}
	for _, name := range []string{"prim", "twice"} {
		if use(name + "(") {
			names = append(names, name)
		}
	}
	for _, name := range []string{strings.SplitN(sh.of, "<", 2)[0]} {
		if strings.Contains(head, "type "+name+"<") {
			names = append(names, name)
		}
	}
	if strings.Contains(program.String(), "Rec") {
		names = append(names, "Rec")
	}
	c.files = map[string]string{"main": fmt.Sprintf("import { %s } from \"./lib/@library\";\n%s", strings.Join(names, ", "), program.String()), "library": library}
	return c
}

// public exports every declaration, so that one a program does not use is no mistake of its own.
func public(declarations string) string {
	var out strings.Builder
	for line := range strings.Lines(declarations) {
		for _, keyword := range []string{"type ", "interface ", "const "} {
			if strings.HasPrefix(line, keyword) {
				out.WriteString("export ")
			}
		}
		out.WriteString(line)
	}
	return out.String()
}

// breach is one rule broken, written after a monad's declarations.
var breaches = map[string]string{
	"wrong_result":      "const bad: %[2]s = Do(m, function* (bind) { const a = yield* bind(prim(1)); return a; });",
	"wrong_function":    "const bad = m.andThen(prim(1), (x) => m.pure(x.length()));",
	"wrong_pure":        "const bad: %[1]s = m.pure(\"s\");",
	"wrong_map":         "const bad: %[1]s = m.map(prim(1), (x) => x > 0);",
	"other_monad":       "const bad = Do(m, function* (bind) { const a = yield* bind(once(1)); return a; });",
	"io_step":           "const bad = Do(m, function* (bind) { yield* print(\"x\"); return yield* bind(prim(1)); });",
	"no_star":           "const bad = Do(m, function* (bind) { const a = yield bind(prim(1)); return a; });",
	"inside":            "const bad = Do(m, function* (bind) { return (yield* bind(prim(1))) + 1; });",
	"in_argument":       "const bad = Do(m, function* (bind) { const a = list(yield* bind(prim(1))); return a.sum(); });",
	"without_bind":      "const bad = Do(m, function* (bind) { const a = yield* prim(1); const b = yield* bind(prim(1)); return a + b; });",
	"in_branch":         "const bad = Do(m, function* (bind) { const a = 1 > 0 ? yield* bind(prim(1)) : 0; return a; });",
	"in_lambda":         "const bad = Do(m, function* (bind) { const a = list(1).map((k) => yield* bind(prim(k))); return a.sum(); });",
	"bind_returned":     "const bad = Do(m, function* (bind) { return bind; });",
	"bind_kept":         "const bad = Do(m, function* (bind) { const step = bind; return yield* step(prim(1)); });",
	"no_parameter":      "const bad = Do(m, function* () { return 1; });",
	"two_parameters":    "const bad = Do(m, function* (bind, other) { return yield* bind(prim(1)); });",
	"no_return":         "const bad = Do(m, function* (bind) { ignore(yield* bind(prim(1))); });",
	"value_dropped":     "const bad = Do(m, function* (bind) { yield* bind(prim(1)); return 1; });",
	"name_unused":       "const bad = Do(m, function* (bind) { const a = yield* bind(prim(1)); return 1; });",
	"let_in_block":      "const bad = Do(m, function* (bind) { let a = yield* bind(prim(1)); return a; });",
	"second_dictionary": "const bad: Monad<MKind> = m;",
	"no_such_method":    "const bad = m.flatMap(prim(1), (x) => m.pure(x));",
	"generic_confused":  "const bad = <F extends Kind>(x: Apply<F, Int>): Apply<F, string> => x;",
	"generic_narrowed":  "const bad = <F extends Kind>(x: Apply<F, Int>): Apply<F, NonZero> => x;",
	"generic_two":       "const bad = <F extends Kind, G extends Kind>(x: Apply<F, Int>): Apply<G, Int> => x;",
	"mixed_arguments":   "const bad = <F extends Kind>(d: Monad<F>, x: Apply<F, Int>): Apply<F, Int> => d.andThen(x, (a) => d.pure(\"s\"));",
	"kind_as_type":      "const bad = (x: MKind): MKind => x;",
	"other_dictionary":  "const bad = Do(optionMonad, function* (bind) { return yield* bind(prim(1)); });",
	"kind_without_arg":  "interface Other extends OwnKind { readonly out: List<Int> }\nconst bad = (x: Apply<Other, Int>): List<Int> => x;",
	"kind_two_fields":   "interface Other extends OwnKind { readonly out: List<this[\"arg\"]>; readonly more: Int }\nconst bad = (x: Apply<Other, Int>): List<Int> => x;",
	"short_dictionary":  "interface Other extends OwnKind { readonly out: List<this[\"arg\"]> }\nconst bad: Monad<Other> = { pure: (v) => list(v), map: (x, f) => x.map(f) };",
	"extra_function":    "interface Other extends OwnKind { readonly out: List<this[\"arg\"]> }\nconst bad: Monad<Other> = { pure: (v) => list(v), map: (x, f) => x.map(f), andThen: (x, f) => x.flatMap(f), flatten: (x) => x };",
	"wrong_law_types":   "interface Other extends OwnKind { readonly out: List<this[\"arg\"]> }\nconst bad: Monad<Other> = { pure: (v) => list(v, v), map: (x, f) => x.map(f), andThen: (x, f) => x };",
	"functor_in_do":     "interface Other extends OwnKind { readonly out: List<this[\"arg\"]> }\nconst f: Functor<Other> = { map: (x, g) => x.map(g) };\nconst bad = Do(f, function* (bind) { return yield* bind(list(1)); });",
}

// internal is what only the compiler's own workings are called.
var internal = regexp.MustCompile(`atKind|stepOf|__monad|__arg|given__|bug in the transpiler|panic:|goroutine \d`)

// monadCases writes the programs over kinds and monads into a folder, runs those that must run,
// asks plain tsc about them, and checks that each breach is refused in the language's words.
func monadCases(root string, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("cases needs a folder to write into")
	}
	rounds := 3
	if len(args) > 1 {
		n, err := strconv.Atoi(args[1])
		if err != nil {
			return err
		}
		rounds = n
	}
	out, err := filepath.Abs(args[0])
	if err != nil {
		return err
	}
	accepted, refused, err := writeCases(out, rounds)
	if err != nil {
		return err
	}
	fmt.Println(accepted, "programs that must run,", refused, "that must be refused")
	langc, err := compiler(root)
	if err != nil {
		return err
	}
	files, err := filepath.Glob(filepath.Join(out, "reject", "*.ts"))
	if err != nil {
		return err
	}
	said := make([]string, len(files))
	each(len(files), func(i int) {
		message, err := command(root, []string{"LANG_ROOT=" + root}, langc, "check", files[i])
		first, _, _ := strings.Cut(message, "\n")
		switch {
		case err == nil:
			said[i] = "ACCEPTED"
		case internal.MatchString(message) || leak.MatchString(first):
			said[i] = "shows the compiler: " + cut(message, 300)
		default:
			_, breach, _ := strings.Cut(strings.TrimSuffix(filepath.Base(files[i]), ".ts"), "_")
			said[i] = first
			if !slices.ContainsFunc(strings.Split(reasons[breach], "|"), func(part string) bool { return part != "" && strings.Contains(first, part) }) {
				said[i] = "REFUSED FOR ANOTHER REASON " + breach + ": " + first
			}
		}
	})
	groups := map[string][]string{}
	for i, file := range files {
		key := cut(noisy.ReplaceAllString(said[i], ""), 150)
		groups[key] = append(groups[key], filepath.Base(file))
	}
	fmt.Println("== refusals, by what was said")
	report(out, groups, 80)
	config, err := json.Marshal(map[string]any{
		"extends": filepath.Join(root, "..", "tsconfig.json"),
		"files":   []string{filepath.Join(root, "..", "TypeStrict.d.ts")},
		"include": []string{"run/**/*.ts"}, "exclude": []string{},
	})
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, "tsconfig.json"), config, 0o644); err != nil {
		return err
	}
	fmt.Println("== plain tsc on the programs that must run")
	if said, err := command(root, nil, filepath.Join(root, "node_modules", ".bin", "tsc"), "-p", out, "--pretty", "false"); err != nil {
		fmt.Println(head(said, 30))
	} else {
		fmt.Println("accepted")
	}
	fmt.Println("== running them")
	return triage(root, []string{filepath.Join(out, "run")})
}

// reasons is what the refusal of each breach must say, any one of the parts between `|`.
var reasons = map[string]string{
	"wrong_result": "expected `", "wrong_pure": "expected `", "wrong_map": "expected `", "wrong_law_types": "expected `",
	"other_monad": "expected `", "other_dictionary": "expected `", "functor_in_do": "expected `Monad<", "wrong_function": "has no `length`",
	"io_step": "a step of this `Do`", "no_star": "a step is written `yield* e`", "inside": "write the step on its own first",
	"in_argument": "write the step on its own first", "without_bind": "takes a step|a step of this `Do`",
	"in_branch": "sure to run once", "in_lambda": "belongs to the `Do` it is written in", "bind_returned": "cannot be passed on",
	"bind_kept": "cannot be passed on", "no_parameter": "exists only as a block", "two_parameters": "takes one name",
	"no_return": "ends with `return`", "value_dropped": "is dropped", "name_unused": "never used", "let_in_block": "only `const` exists",
	"second_dictionary": "already has its dictionary", "no_such_method": "has no `flatMap`", "extra_function": "has no field `flatten`",
	"generic_confused": "the kind is not known", "generic_narrowed": "the kind is not known", "generic_two": "the kind is not known",
	"mixed_arguments": "the kind is not known", "kind_as_type": "names a kind, not the type", "short_dictionary": "`andThen` is missing",
	"kind_without_arg": "`interface` only declares a kind", "kind_two_fields": "`interface` only declares a kind",
}

// writeCase writes a program and what it must print; the files it imports go beside it under
// names of its own, which `@key` stands for where they are imported.
func writeCase(write func(path, text string), run, name string, c writtenCase) {
	texts := map[string]string{}
	maps.Copy(texts, c.files)
	for key := range c.files {
		for file, text := range texts {
			texts[file] = strings.ReplaceAll(text, "@"+key, name+"_"+key)
		}
	}
	for key, text := range texts {
		if key == "main" {
			write(filepath.Join(run, name+".ts"), text)
		} else {
			write(filepath.Join(run, "lib", name+"_"+key+".ts"), text)
		}
	}
	write(filepath.Join(run, name+".out"), c.output)
}

// writeCases writes the programs that must run and those that must be refused.
func writeCases(out string, rounds int) (accepted, refused int, err error) {
	run, reject := filepath.Join(out, "run"), filepath.Join(out, "reject")
	for _, dir := range []string{filepath.Join(run, "lib"), reject} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return 0, 0, err
		}
	}
	write := func(path, text string) {
		if err == nil {
			err = os.WriteFile(path, []byte(text), 0o644)
		}
	}
	for _, sh := range shapes {
		for _, way := range ways {
			for round := range rounds {
				name := fmt.Sprintf("%s_%s_%d", sh.name, way, round)
				c := compose(sh, way, uint64(round))
				writeCase(write, run, name, c)
				accepted++
			}
		}
		for name, line := range breaches {
			if name == "other_dictionary" && sh.name == "option" {
				continue // an `Option` is what `optionMonad` takes
			}
			text := line
			if strings.Contains(line, "%[") {
				text = fmt.Sprintf(line, fmt.Sprintf(sh.of, "Int"), fmt.Sprintf(sh.of, "string"))
			}
			// everything is exported, so that the breach is all there is to say
			write(filepath.Join(reject, sh.name+"_"+name+".ts"), public(sh.decls+text+"\n")+"export const main: Main = print(observe(prim(1)));\n")
			refused++
		}
	}
	for at, k := range onlyMaps {
		for round := range rounds {
			writeCase(write, run, fmt.Sprintf("maps_%s_%d", k.name, round), mapping(at, round))
			accepted++
		}
	}
	return accepted, refused, err
}
