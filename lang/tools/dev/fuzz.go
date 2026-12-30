// Random programs that share lists and dictionaries in every way, run without and with in-place
// updates. Stage two turns a persistent update into an in-place one when it proves nobody can
// tell, so a program whose output differs is a hole in that proof.
package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// shared are the helpers the random scenarios call; unused ones are left out of a program.
const shared = `
type Box = { readonly items: List<Int>; readonly other: List<Int> };
type D = Dict<Int, Int>;
type Pair = { readonly one: D; readonly two: D };
const noD = (): D => dict<Int, Int>(intOrd);
const said = (d: D): string => ` + "`${d.size().show()}:${d.fold(0, (a: Int, k, v) => (a * 31 + k + v * 7) % 100003).show()}`" + `;
const weigh = (d: D): Int => d.fold(0, (a: Int, k, v) => (a * 3 + k + v) % 100003);
const put1 = (d: D, k: Int): D => d.set(k, weigh(d));
const drop1 = (d: D, k: Int): D => d.remove(k);
const fill = (d: D, i: Int, n: Int): D => i < n ? fill(d.set(i * 37 % 101, i), i + 1, n) : d;
const thin = (d: D, i: Int, n: Int): D => i < n ? thin(d.remove(i * 11 % 101), i + 1, n) : d;
const keptD = (d: D, seen: List<D>, i: Int): List<D> =>
  i < 4 ? keptD(d.set(i, i), seen.append(d), i + 1) : seen;
const beside_ = (a: D, b: D, i: Int): D => i < 4 ? beside_(a.set(i, weigh(b)), a, i + 1) : a.set(200, weigh(b));
const foldPut = (keys: List<Int>, start: D): D => keys.fold(start, (acc: D, k) => acc.set(k, k + acc.get(k).orElse(1)));
const foldPair = (keys: List<Int>, start: Pair): Pair =>
  keys.fold(start, (acc: Pair, k) => ({ one: acc.one.set(k, k), two: k % 3 === 0 ? acc.one : acc.two.set(k, weigh(acc.one)) }));
const foldKeep = (keys: List<Int>, start: D): List<D> =>
  keys.fold(list<D>(start), (seen: List<D>, k) => seen.append(seen.last().orElse(start).set(k, k)));
const foldList = (keys: List<Int>, start: List<Int>): List<Int> =>
  keys.fold(start, (acc: List<Int>, k) => acc.append(total(acc)).set(0, k));
const show = (xs: List<Int>): string => join(xs.map((x) => x.show()), ",");
const fresh_ = (): List<Int> => range(0, 6);
const head_ = (xs: List<Int>): Int => xs.get(0).orElse(-1);
const total = (xs: List<Int>): Int => xs.fold(0, (a: Int, x) => (a * 3 + x) % 100003);
const poke = (xs: List<Int>): List<Int> => xs.set(0, head_(xs) + 100);
const same_ = (xs: List<Int>): List<Int> => xs;
const either = (b: boolean, xs: List<Int>, ys: List<Int>): List<Int> => b ? xs : ys;
const wrap = (xs: List<Int>, ys: List<Int>): Box => ({ items: xs, other: ys });
const unwrap = (b: Box): List<Int> => b.items;
const readWrite = (r: List<Int>, w: List<Int>): List<Int> => w.set(0, total(r));
const writeRead = (w: List<Int>, r: List<Int>): List<Int> => w.set(0, total(r));
const lenWrite = (n: Int, w: List<Int>): List<Int> => w.set(0, n);
const identity = <T>(v: T): T => v;
const sumFrom = (xs: List<Int>, i: Int, t: Int): Int =>
  i < xs.len() ? sumFrom(xs, i + 1, t + xs.at(i)) : t;
const pingAt = (a: List<Int>, b: List<Int>, i: Int): List<Int> =>
  i < 3 ? pongAt(a.set(i, sumFrom(b, 0, i)), a, i + 1) : a;
const pongAt = (a: List<Int>, b: List<Int>, i: Int): List<Int> =>
  i < 3 ? pingAt(b.swap(0, i), a, i + 1) : a.set(0, b.at(0));
type Deep = { readonly box: Box; readonly n: Int };
const deepen = (xs: List<Int>, ys: List<Int>): Deep => ({ box: wrap(xs, ys), n: 0 });
const loopDeep = (d: Deep, i: Int): Deep =>
  i < 3 ? loopDeep({ box: { items: d.box.items.set(i, sumFrom(d.box.other, 0, i)), other: d.box.items }, n: d.n }, i + 1) : d;
const reader = (xs: List<Int>): (() => Int) => () => total(xs);
const buildOnce = (xs: List<Int>): List<Int> => {
  const zero = range(0, 4).fold(0, (a: Int, k) => a + k) - 6;
  const made = loopSame(xs.take(3), xs, zero);
  return made.concat(xs);
};
const buildLoop = (xs: List<Int>): List<Int> => range(0, 3).fold(xs, (acc: List<Int>, k) => buildOnce(acc.set(0, k)).take(6));
const loopSame = (a: List<Int>, b: List<Int>, i: Int): List<Int> =>
  i < 3 ? loopSame(a.set(i, total(b)), b, i + 1) : a;
const loopTrail = (a: List<Int>, b: List<Int>, i: Int): List<Int> =>
  i < 3 ? loopTrail(a.set(i, total(b)), a, i + 1) : a.set(0, total(b));
const loopTurn = (a: List<Int>, b: List<Int>, i: Int): List<Int> =>
  i < 3 ? loopTurn(b.swap(0, i), a, i + 1) : a.set(0, total(b));
const through = (b: Box, k: Int): Box => {
  const c: Box = { items: b.items, other: b.other };
  const seen = b.items.get(0).orElse(k);
  return k < 3 && b.items.len() > k ? through({ items: c.items.set(k, seen + k), other: c.other }, k + 1) : b;
};
const beside2 = (b: Box, k: Int): List<Int> => {
  const c: Box = { items: b.items, other: b.items };
  const made = c.items.len() > 0 ? c.items.set(0, k) : c.items;
  return made.concat(c.other);
};
const kept2 = (b: Box, k: Int): Box => {
  const c: Box = { items: b.items, other: b.other };
  const made = c.items.len() > 0 ? c.items.set(0, total(b.items) + k) : c.items;
  return { items: made, other: b.items };
};
const loopState = (s: Box, i: Int): Box =>
  i < 3 ? loopState({ items: s.items.set(i, i), other: s.items }, i + 1) : s;
const loopKeep = (s: Box, i: Int): Box =>
  i < 3 ? loopKeep({ items: s.items.set(i, total(s.other)), other: s.other }, i + 1) : s;
const loopGrow = (a: List<Int>, i: Int): List<Int> =>
  i < 3 ? loopGrow(a.append(total(a)).set(0, i).dropLast(), i + 1) : a;
`

// pick gives one of the choices.
func pick[T any](r *rand.Rand, choices ...T) T { return choices[r.IntN(len(choices))] }

// recent gives an index near the end of n, so values go dead and chains form.
func recent(r *rand.Rand, n int, rate float64) int {
	return n - 1 - min(int(r.ExpFloat64()/rate), n-1)
}

// someOf gives k different elements, in a random order.
func someOf[T any](r *rand.Rand, from []T, k int) []T {
	out := slices.Clone(from)
	r.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out[:min(k, len(out))]
}

// declared is the name a `const` line or a helper declares.
func declared(line string) string { return strings.TrimSuffix(strings.Fields(line)[1], ":") }

// mentions reports whether a text uses a name.
func mentions(text, name string) bool {
	return word(name).MatchString(text)
}

// scenario writes one function from its lines, dropping the names nothing shown uses, since the
// language refuses unused ones.
func scenario(number int, lines, shown []string) string {
	used := strings.Join(shown, " ")
	var kept []string
	for _, line := range slices.Backward(lines) {
		if mentions(used, declared(line)) {
			kept = append(kept, line)
			_, value, _ := strings.Cut(line, " = ")
			used += " " + value
		}
	}
	slices.Reverse(kept)
	return fmt.Sprintf("const s%d = (): string => {\n  %s\n  return `%s`;\n};\n", number, strings.Join(kept, "\n  "), strings.Join(shown, " "))
}

// dictScenario shares dictionaries in every way: versions kept, branched, folded and looped over.
func dictScenario(r *rand.Rand, number int) string {
	names := []string{"d0"}
	lines := []string{fmt.Sprintf("const d0: D = fill(noD(), 0, %d);", r.IntN(90))}
	var expr func(depth int) string
	expr = func(depth int) string {
		if depth <= 0 || r.Float64() < 0.3 {
			return names[recent(r, len(names), 0.7)]
		}
		x := expr(depth - 1)
		k := r.IntN(120)
		switch pick(r, "set", "set", "set", "remove", "put", "drop", "fill", "thin", "beside", "fold", "pair", "cond", "setFrom", "history") {
		case "set":
			return fmt.Sprintf("%s.set(%d, %d)", x, k, k)
		case "setFrom":
			return fmt.Sprintf("%s.set(%d, weigh(%s))", x, k, expr(depth-1))
		case "remove":
			return fmt.Sprintf("%s.remove(%d)", x, k)
		case "put":
			return fmt.Sprintf("put1(%s, %d)", x, k)
		case "drop":
			return fmt.Sprintf("drop1(%s, %d)", x, k)
		case "fill":
			return fmt.Sprintf("fill(%s, 0, %d)", x, r.IntN(60))
		case "thin":
			return fmt.Sprintf("thin(%s, 0, %d)", x, r.IntN(60))
		case "beside":
			return fmt.Sprintf("beside_(%s, %s, 0)", x, expr(depth-1))
		case "fold":
			return fmt.Sprintf("foldPut(%s, %s)", pick(r, "fresh_()", "range(0, 40)"), x)
		case "pair":
			return fmt.Sprintf("foldPair(range(0, 12), { one: %s, two: %s }).%s", x, expr(depth-1), pick(r, "one", "two"))
		case "history":
			return fmt.Sprintf("%s.get(%d).orElse(noD())", pick(r, "keptD("+x+", list<D>(), 0)", "foldKeep(fresh_(), "+x+")"), r.IntN(4))
		}
		return fmt.Sprintf("(%s ? %s : %s)", pick(r, "true", "false"), x, expr(depth-1))
	}
	for i, last := 1, 4+r.IntN(8); i < last; i++ {
		name := "d" + strconv.Itoa(i)
		lines = append(lines, fmt.Sprintf("const %s: D = %s;", name, expr(3)))
		names = append(names, name)
	}
	var shown []string
	for _, n := range someOf(r, names, 1+r.IntN(3)) {
		shown = append(shown, "${said("+n+")}")
	}
	return scenario(number, lines, shown)
}

// listValue is a list's name or expression and the shortest length it can have.
type listValue struct {
	text string
	n    int
}

// boxValue is a record of two lists and their lengths.
type boxValue struct {
	name string
	a, b int
}

// lists builds one scenario over lists.
type lists struct {
	r                     *rand.Rand
	values                []listValue
	boxes                 []boxValue
	readers, notes, lines []string
	n                     int
}

// name makes a new name.
func (s *lists) name(prefix string) string {
	s.n++
	return prefix + strconv.Itoa(s.n)
}

// atom is a list already made.
func (s *lists) atom() listValue {
	r := s.r
	if len(s.boxes) > 0 && r.Float64() < 0.15 {
		b := pick(r, s.boxes...)
		if r.Float64() < 0.5 {
			return listValue{b.name + ".items", b.a}
		}
		return listValue{b.name + ".other", b.b}
	}
	return s.values[recent(r, len(s.values), 0.6)]
}

// listOps are the ways one list is made from another, the common ones repeated.
var listOps = []string{"set", "set", "set", "swap", "update", "append", "dropLast", "insertAt", "removeAt",
	"take", "drop", "concat", "map", "reverse", "poke", "same", "either", "ternary", "wrap",
	"readWrite", "writeRead", "lenWrite", "identity", "loopSame", "loopTrail", "loopTurn",
	"loopGrow", "fold", "sumFrom", "deep", "loopDeep", "ping", "atRead", "foldList", "built", "builtLoop", "through", "beside2", "kept2",
	"sortBy", "sorted", "reverse"}

// expr writes a list expression; an operation that does not fit the length gives its operand.
func (s *lists) expr(depth int) listValue {
	r := s.r
	if depth <= 0 || r.Float64() < 0.35 {
		if r.Float64() < 0.93 {
			return s.atom()
		}
		return listValue{"fresh_()", 6}
	}
	x := s.expr(depth - 1)
	k, n, t := r.IntN(50), x.n, x.text
	at := func(length int) int { return r.IntN(length) }
	out := func(n int, format string, args ...any) listValue { return listValue{fmt.Sprintf(format, args...), n} }
	switch kind := pick(r, listOps...); kind {
	case "set":
		if n > 0 {
			if r.Float64() < 0.4 {
				y := s.expr(depth - 1)
				return out(n, "%s.set(%d, total(%s))", t, at(n), y.text)
			}
			return out(n, "%s.set(%d, %d)", t, at(n), k)
		}
	case "swap":
		if n > 0 {
			return out(n, "%s.swap(%d, %d)", t, at(n), at(n))
		}
	case "update":
		if n > 0 {
			y := s.expr(depth - 1)
			return out(n, "%s.update(%d, (v) => (v + total(%s)) %% 1000)", t, at(n), y.text)
		}
	case "append":
		return out(n+1, "%s.append(%d)", t, k)
	case "dropLast":
		return out(max(n-1, 0), "%s.dropLast()", t)
	case "insertAt":
		return out(n+1, "%s.insertAt(%d, %d)", t, at(n+1), k)
	case "removeAt":
		if n > 0 {
			return out(n-1, "%s.removeAt(%d)", t, at(n))
		}
	case "take":
		m := r.IntN(7)
		return out(min(m, n), "%s.take(%d)", t, m)
	case "drop":
		m := r.IntN(4)
		return out(max(n-m, 0), "%s.drop(%d)", t, m)
	case "concat":
		y := s.expr(depth - 1)
		return out(n+y.n, "%s.concat(%s)", t, y.text)
	case "map":
		return out(n, "%s.map((v) => v + 1)", t)
	case "reverse":
		return out(n, "%s.reverse()", t)
	case "sortBy":
		return out(n, "%s.sortBy(intOrd)", t)
	case "sorted":
		return out(n, "%s.sorted()", t)
	case "poke":
		if n > 0 {
			return out(n, "poke(%s)", t)
		}
	case "same":
		return out(n, "same_(%s)", t)
	case "either", "ternary":
		y := s.expr(depth - 1)
		b := pick(r, "true", "false")
		if kind == "either" {
			return out(min(n, y.n), "either(%s, %s, %s)", b, t, y.text)
		}
		return out(min(n, y.n), "(%s ? %s : %s)", b, t, y.text)
	case "wrap":
		y := s.expr(depth - 1)
		return out(n, "unwrap(wrap(%s, %s))", t, y.text)
	case "readWrite", "writeRead":
		y := s.expr(depth - 1)
		if kind == "readWrite" && y.n > 0 {
			return out(y.n, "readWrite(%s, %s)", t, y.text)
		}
		if kind == "writeRead" && n > 0 {
			return out(n, "writeRead(%s, %s)", t, y.text)
		}
	case "sumFrom":
		if n > 0 {
			i := at(n)
			return out(n, "%s.set(%d, sumFrom(%s, 0, 0))", t, i, s.atom().text)
		}
	case "deep":
		y := s.expr(depth - 1)
		return out(n, "deepen(%s, %s).box.items", t, y.text)
	case "loopDeep":
		if n >= 3 {
			y := s.expr(depth - 1)
			return out(n, "loopDeep(deepen(%s, %s), 0).box.%s", t, y.text, pick(r, "items", "other"))
		}
	case "ping":
		if n >= 3 {
			if y := s.expr(depth - 1); y.n >= 3 {
				return out(min(n, y.n), "pingAt(%s, %s, 0)", t, y.text)
			}
		}
	case "atRead":
		if n > 0 { // a list beside a read of it, both as arguments
			a := s.atom()
			return out(n, "writeRead(%s, %s).set(%d, %s.at(0))", t, a.text, at(n), t)
		}
	case "foldList":
		if n > 0 {
			return out(max(n, 1), "foldList(%s, %s)", s.atom().text, t)
		}
	case "lenWrite":
		if n > 0 {
			return out(n, "lenWrite(total(%s), %s)", t, t)
		}
	case "built":
		if n >= 3 {
			return out(n+3, "buildOnce(%s)", t)
		}
	case "builtLoop":
		if n >= 6 {
			return out(6, "buildLoop(%s)", t)
		}
	case "through":
		y := s.expr(depth - 1)
		return out(min(n, y.n), "through(wrap(%s, %s), 0).%s", t, y.text, pick(r, "items", "other"))
	case "beside2":
		return out(2*n, "beside2(wrap(%s, %s), %d)", t, t, k)
	case "kept2":
		return out(n, "kept2(wrap(%s, fresh_()), %d).%s", t, k, pick(r, "items", "other"))
	case "identity":
		return out(n, "identity<List<Int>>(%s)", t)
	case "loopSame", "loopTrail":
		if n >= 3 {
			y := s.expr(depth - 1)
			return out(n, "%s(%s, %s, 0)", kind, t, y.text)
		}
	case "loopTurn":
		if n >= 3 {
			if y := s.expr(depth - 1); y.n >= 3 {
				return out(min(n, y.n), "loopTurn(%s, %s, 0)", t, y.text)
			}
		}
	case "loopGrow":
		if n > 0 {
			return out(n, "loopGrow(%s, 0)", t)
		}
	case "fold":
		if n > 0 {
			return out(n, "%s.fold(%s, (acc: List<Int>, v) => acc.set(0, v + total(acc)))", t, t)
		}
	}
	return x
}

// line adds a line to the scenario.
func (s *lists) line(format string, args ...any) {
	s.lines = append(s.lines, fmt.Sprintf(format, args...))
}

// statement declares one more value.
func (s *lists) statement() {
	r := s.r
	roll := r.IntN(100)
	switch {
	case roll < 60:
		v := s.expr(3)
		name := s.name("v")
		s.line("const %s: List<Int> = %s;", name, v.text)
		s.values = append(s.values, listValue{name, v.n})
	case roll < 69:
		x, y := s.expr(2), s.expr(2)
		name := s.name("b")
		how := pick(r, fmt.Sprintf("{ items: %s, other: %s }", x.text, y.text), fmt.Sprintf("wrap(%s, %s)", x.text, y.text), fmt.Sprintf("identity<Box>(wrap(%s, %s))", x.text, y.text))
		s.line("const %s: Box = %s;", name, how)
		s.boxes = append(s.boxes, boxValue{name, x.n, y.n})
	case roll < 78:
		x := s.expr(2)
		name := s.name("n")
		s.line("const %s = total(%s).show();", name, x.text)
		s.notes = append(s.notes, name)
	case roll < 82:
		x := s.expr(1)
		name := s.name("f")
		s.line("const %s = %s;", name, pick(r, "reader("+x.text+")", "(): Int => total("+x.text+")"))
		s.readers = append(s.readers, name)
	case roll < 86:
		x, y := s.expr(2), s.expr(2)
		all, name := s.name("all"), s.name("v")
		s.line("const %s = list<List<Int>>(%s, %s);", all, x.text, y.text)
		s.line("const %s: List<Int> = %s.get(0).orElse(fresh_());", name, all)
		s.values = append(s.values, listValue{name, x.n})
	case roll < 90:
		x := s.expr(2)
		held, name := s.name("o"), s.name("v")
		s.line("const %s: Option<List<Int>> = some(%s);", held, x.text)
		s.line("const %s: List<Int> = %s.orElse(fresh_());", name, held)
		s.values = append(s.values, listValue{name, x.n})
	case roll < 95:
		usable := slices.DeleteFunc(slices.Clone(s.boxes), func(b boxValue) bool { return b.a < 3 })
		if len(usable) > 0 {
			b := pick(r, usable...)
			name := s.name("b")
			which := pick(r, "loopState", "loopKeep")
			s.line("const %s = %s(%s, 0);", name, which, b.name)
			if which == "loopState" {
				b.b = b.a
			}
			s.boxes = append(s.boxes, boxValue{name, b.a, b.b})
		}
	case len(s.boxes) > 0:
		b := s.boxes[len(s.boxes)-1]
		name := s.name("v")
		field, size := "items", b.a
		if r.IntN(2) == 1 {
			field, size = "other", b.b
		}
		s.line("const %s: List<Int> = %s.%s;", name, b.name, field)
		s.values = append(s.values, listValue{name, size})
	}
}

// listScenario writes one function over lists, showing only some of what it made: the others are
// dead and may be reused.
func listScenario(r *rand.Rand, number int) string {
	s := &lists{r: r}
	for range 2 {
		name := s.name("v")
		s.line("const %s: List<Int> = fresh_();", name)
		s.values = append(s.values, listValue{name, 6})
	}
	for range 3 + r.IntN(9) {
		s.statement()
	}
	var shown []string
	for _, v := range someOf(r, s.values, 1+r.IntN(3)) {
		shown = append(shown, "${show("+v.text+")}")
	}
	for _, b := range someOf(r, s.boxes, r.IntN(3)) {
		shown = append(shown, "${show("+b.name+"."+pick(r, "items", "other")+")}")
	}
	for _, f := range s.readers {
		shown = append(shown, "${"+f+"().show()}")
	}
	for _, n := range s.notes {
		shown = append(shown, "${"+n+"}")
	}
	r.Shuffle(len(shown), func(i, j int) { shown[i], shown[j] = shown[j], shown[i] })
	return scenario(number, s.lines, shown)
}

// words keeps the expression for each name: a program's generation asks for the same ones again
// and again.
var words_ sync.Map

// word matches a name standing as a word.
func word(name string) *regexp.Regexp {
	if known, ok := words_.Load(name); ok {
		return known.(*regexp.Regexp)
	}
	known, _ := words_.LoadOrStore(name, regexp.MustCompile(`\b`+regexp.QuoteMeta(name)+`\b`))
	return known.(*regexp.Regexp)
}

// helperStart is where one helper ends and the next begins.
var helperStart = regexp.MustCompile(`\n(const|type) `)

// randomProgram writes the program of a seed: thirty scenarios and the helpers they call.
func randomProgram(seed int) string {
	const count = 30
	r := rand.New(rand.NewPCG(uint64(seed), 17))
	scenarios := make([]string, count)
	calls := make([]string, count)
	for i := range count {
		if i%3 == 2 {
			scenarios[i] = dictScenario(r, i)
		} else {
			scenarios[i] = listScenario(r, i)
		}
		calls[i] = fmt.Sprintf("s%d()", i)
	}
	text := strings.TrimSpace(shared)
	var helpers []string
	from := 0
	for _, at := range helperStart.FindAllStringIndex(text, -1) {
		helpers = append(helpers, text[from:at[0]])
		from = at[0] + 1
	}
	helpers = append(helpers, text[from:])
	// helpers nothing calls are refused too; they may call one another, in either order
	used, kept := strings.Join(scenarios, " "), make([]bool, len(helpers))
	for more := true; more; {
		more = false
		for i, block := range helpers {
			if !kept[i] && mentions(used, declared(block)) {
				_, body, _ := strings.Cut(block, "=")
				kept[i], more, used = true, true, used+" "+body
			}
		}
	}
	var parts []string
	for i, block := range helpers {
		if kept[i] {
			parts = append(parts, block)
		}
	}
	parts = append(append(parts, scenarios...), fmt.Sprintf("export const main: Main = pure(unit).andThen(() => print(join(list(%s), \"\\n\")));\n", strings.Join(calls, ", ")))
	return strings.Join(parts, "\n")
}

// outcome is what one program did at one setting.
type outcome struct {
	code         int
	stdout, said string
}

// bothWays runs a seed's program without and with stage two, and says what stage two did to it or
// what went wrong.
func bothWays(root string, seed int) (map[string]int, string) {
	dir := filepath.Join(root, ".build", "fuzz", strconv.Itoa(seed))
	source := filepath.Join(dir, "p.ts")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err.Error()
	}
	if err := os.WriteFile(source, []byte(randomProgram(seed)), 0o644); err != nil {
		return nil, err.Error()
	}
	fail := func(what, said string) (map[string]int, string) {
		return nil, fmt.Sprintf("seed %d: %s\n%s", seed, what, cut(said, 2000))
	}
	got := map[string]outcome{}
	done := map[string]int{}
	for _, mode := range []string{"none", "refined"} {
		opt := "none"
		if mode == "refined" {
			opt = "stmt,fuse,loops"
		}
		out := filepath.Join(dir, mode)
		program := filepath.Join(out, "program")
		// with stage two, the Go is built only once that stage has had it
		compile := emitted
		if mode == "none" {
			compile = func(root, langc, src, dir string, env []string) (string, string, error) {
				return built(root, langc, src, dir, env)
			}
		}
		if _, _, err := compile(root, filepath.Join(root, ".build", "langc"), source, out, []string{"OPT=" + opt}); err != nil {
			return fail("failed ("+mode+")", err.Error())
		}
		if mode == "refined" { // stage two is run on its own, to count what it did
			main := filepath.Join(out, "main.go")
			said, err := command(root, nil, filepath.Join(root, ".build", "refine"), main)
			if err != nil || strings.Contains(said, "discarded") {
				return fail("refine failed", said)
			}
			lines := strings.Split(strings.TrimSpace(said), "\n")
			if err := json.Unmarshal([]byte(lines[len(lines)-1]), &done); err != nil {
				return fail("refine said something unreadable", said)
			}
			if said, err := command(root, nil, "go", "build", "-o", program, main); err != nil {
				return fail("go build failed (refined)", said)
			}
		}
		r := execute(root, nil, 300*time.Second, "", program)
		got[mode] = outcome{r.code, r.stdout, cut(r.stderr, 500)}
	}
	a, b := got["none"], got["refined"]
	if a == b && a.code == 0 {
		os.RemoveAll(dir) // only a program that fails is kept
		return done, ""
	}
	left, right := strings.Split(a.stdout, "\n"), strings.Split(b.stdout, "\n")
	line := -1
	for i := range min(len(left), len(right)) {
		if left[i] != right[i] {
			line = i
			break
		}
	}
	return fail(fmt.Sprintf("DIFFERENT (scenario s%d) exit %d/%d", line, a.code, b.code), a.said+" "+b.said+"\nsource: "+source)
}

// fuzz runs the random programs: how many, and the first seed.
func fuzz(root string, args []string) error {
	count, first := 40, 1
	for i, into := range []*int{&count, &first} {
		if i < len(args) {
			n, err := strconv.Atoi(args[i])
			if err != nil {
				return err
			}
			*into = n
		}
	}
	if _, err := compiler(root); err != nil {
		return err
	}
	if said, err := command(root, nil, "go", "build", "-o", filepath.Join(root, ".build", "refine"), "./refine/tool"); err != nil {
		return fmt.Errorf("%s", said)
	}
	done, failures := make([]map[string]int, count), make([]string, count)
	// each program has its own folder
	each(count, func(i int) { done[i], failures[i] = bothWays(root, first+i) })
	totals := map[string]int{}
	var failed []string
	for i := range count {
		if failures[i] != "" {
			failed = append(failed, failures[i])
			continue
		}
		for k, v := range done[i] {
			totals[k] += v
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("%d of %d programs failed; the first:\n%s", len(failed), count, failed[0])
	}
	fmt.Printf("%d programs agree; %v\n", count, totals)
	return nil
}
