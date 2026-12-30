// Programs that pass a value through chains of features and check it comes out unchanged. Every
// wrapper gives back what it is given, so a chain needs no worked-out answer: the program prints
// whether what came out is what went in.
package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// pair is a name and a text, kept in the order written.
type pair struct{ name, text string }

// kind is a type with a value and a different value of the same type.
type kind struct{ name, typ, value, other string }

// kinds are the sorts of value sent through the chains.
var kinds = []kind{
	{"int", "Int", "7", "8"},
	{"float", "number", "2.5", "3.5"},
	{"text", "string", `"hi"`, `"yo"`},
	{"bool", "boolean", "true", "false"},
	{"byte", "Byte", "9", "1"},
	{"tuple", "[Int, string]", `[1, "a"]`, `[2, "b"]`},
	{"record", "Rec", `{ a: 1, b: "x" }`, `{ a: 2, b: "y" }`},
	{"union", "Sh", `{ tag: "c", r: 3 }`, `{ tag: "d" }`},
	{"option", "Option<Int>", "some(3)", "none<Int>()"},
	{"result", "Result<Int, string>", "ok<Int, string>(4)", `err<string, Int>("no")`},
	{"list", "List<Int>", "list(1, 2)", "list<Int>()"},
	{"nested", "List<Option<Rec>>", `list<Option<Rec>>(some({ a: 1, b: "z" }), none<Rec>())`, "list<Option<Rec>>()"},
	{"dict", "Dict<string, Int>", `dict<string, Int>(textOrd).set("k", 1)`, "dict<string, Int>(textOrd)"},
	{"mixed", "Mix", `"m"`, "5"},
	{"bytes", "Bytes", `utf8("ab")`, "noBytes"},
	{"range", "Between<1, 9>", "between<1, 9>(5).orElse(1)", "between<1, 9>(2).orElse(1)"},
	{"nonzero", "NonZero", "3", "4"},
	{"vec", "Vec<Int, 2>", "vec(1, 2)", "vec(3, 4)"},
	{"boxed", "Node", "{ next: some({ next: none<Node>(), v: 1 }), v: 2 }", "{ next: none<Node>(), v: 0 }"},
	{"deep", "Result<List<[Int, Sh]>, Option<Mix>>", `ok<List<[Int, Sh]>, Option<Mix>>(list<[Int, Sh]>([1, { tag: "d" }]))`, "err<Option<Mix>, List<[Int, Sh]>>(some<Mix>(1))"},
}

// declarations are the types a program may need, by name.
var declarations = []pair{
	{"Rec", "type Rec = { a: Int; b: string };"},
	{"Sh", `type Sh = { tag: "c"; r: Int } | { tag: "d" };`},
	{"Mix", "type Mix = Int | string;"},
	{"Node", "type Node = { next: Option<Node>; v: Int };"},
	{"Box", "type Box<A> = { v: A; n: Int };"},
	{"Held", `type Held<A> = { tag: "has"; v: A } | { tag: "no" };`},
}

// helpers are the functions a wrapper may call, by name.
var helpers = []pair{
	{"same_", "const same_ = <A>(x: A): A => x;"},
	{"apply_", "const apply_ = <A, B>(f: (x: A) => B, x: A): B => f(x);"},
	{"box_", "const box_ = <A>(x: A): Box<A> => ({ v: x, n: 1 });"},
	{"pair_", "const pair_ = <A>(x: A): [A, Int] => [x, 1];"},
	{"put_", "const put_ = <A>(b: Box<A>, x: A): Box<A> => ({ ...b, v: x });"},
	{"wrap_", `const wrap_ = <A>(x: A): Held<A> => ({ tag: "has", v: x });`},
	{"unwrap_", "const unwrap_ = <A>(h: Held<A>, w: A): A => match(h, { has: (x) => x.v, no: () => w });"},
	{"keep_", "const keep_ = <A>(x: A): (() => A) => (): A => x;"},
	{"down_", "const down_ = <A>(n: Int, x: A): A => n <= 0 ? x : down_(n - 1, x);"},
}

// wrappers give back the value they are given: {e} is it so far, {T} its type, {w} another value.
var wrappers = []pair{
	{"arrow", "((x: {T}): {T} => x)({e})"},
	{"generic", "same_<{T}>({e})"},
	{"handed", "apply_((x: {T}): {T} => x, {e})"},
	{"handedGeneric", "apply_<{T}, {T}>(same_, {e})"},
	{"listAt", "list<{T}>({w}, {e}).map((x) => x).at(1)"},
	{"filtered", "list<{T}>({e}, {w}).reverse().filter((_) => true).at(1)"},
	{"folded", "list<{T}>({w}, {e}).fold<{T}>({w}, (_, x) => x)"},
	{"option", "match(some<{T}>({e}), { some: (s) => s.value, none: () => {w} })"},
	{"chained", `match(some<{T}>({e})).case({ tag: "some" }, (s) => s.value).else((_) => {w})`},
	{"result", "match(ok<{T}, string>({e}), { ok: (r) => r.value, err: (_) => {w} })"},
	{"error", "match(err<{T}, Int>({e}), { ok: (_) => {w}, err: (x) => x.error })"},
	{"boxed", "box_<{T}>({e}).v"},
	{"paired", "pair_<{T}>({e})[0]"},
	{"spread", "put_<{T}>(box_<{T}>({w}), {e}).v"},
	{"fieldSet", "field(box_<{T}>({e}), (b) => b.n).set(2).v"},
	{"fieldPut", "field(box_<{T}>({w}), (b) => b.v).set({e}).v"},
	{"ternary", "(1 < 2 ? {e} : {w})"},
	{"held", "unwrap_<{T}>(wrap_<{T}>({e}), {w})"},
	{"closure", "keep_<{T}>({e})()"},
	{"recursed", "down_<{T}>(3, {e})"},
	{"numbered", "list<{T}>({e}).enumerate().map((p) => p.item).at(0)"},
	{"flat", "list<{T}>({e}).flatMap((x) => list<{T}>(x, x)).take(1).at(0)"},
	{"zipped", "list<{T}>({e}).zip(list(1)).map((p) => p.first).at(0)"},
	{"keyed", "match(dict<Int, {T}>(intOrd).set(1, {e}).get(1), { some: (s) => s.value, none: () => {w} })"},
	{"found", "match(list<{T}>({e}).find((_) => true), { some: (s) => s.value, none: () => {w} })"},
	{"parts", "list<{T}>({w}, {e}).drop(1).takeWhile((_) => true).at(0)"},
}

// inEffect is how a chain's value is taken through an effect before it is compared.
var inEffect = map[string]string{
	"do":       "  const r{i} = {e};",
	"cell":     "  const c{i} = yield* atomically(ref({e}));\n  const r{i} = yield* atomically(c{i}.read());",
	"parallel": "  const p{i} = yield* parallel(list(1, 2), (_) => pure({e}));\n  const r{i} = p{i}.at(1);",
	"forked":   "  const r{i} = yield* scoped((s) => s.fork(pure({e})).andThen((t) => t.join()));",
}

// modes are how programs look at their results, in the proportion they are written.
var modes = []string{"plain", "plain", "plain", "equal", "do", "cell", "parallel", "forked"}

// chain is one kind of value and the wrappers it goes through, innermost first.
type chain struct {
	kind  kind
	steps []pair
}

// code writes the expression of a chain.
func (c chain) code() string {
	e := "v_" + c.kind.name
	for _, w := range c.steps {
		e = strings.NewReplacer("{e}", e, "{T}", c.kind.typ, "{w}", "w_"+c.kind.name).Replace(w.text)
	}
	return e
}

// program writes one program from several chains, declaring only what it uses.
func program(cases []chain, mode string) string {
	var values, lines []string
	for _, c := range cases {
		e := c.code()
		value := fmt.Sprintf("const v_%s: %s = %s;", c.kind.name, c.kind.typ, c.kind.value)
		if !slices.Contains(values, value) {
			values = append(values, value)
		}
		other := fmt.Sprintf("const w_%s: %s = %s;", c.kind.name, c.kind.typ, c.kind.other)
		if strings.Contains(e, "w_"+c.kind.name) && !slices.Contains(values, other) {
			values = append(values, other)
		}
		lines = append(lines, e)
	}
	var body strings.Builder
	switch mode {
	case "plain", "equal":
		body.WriteString("export const main: Main = print(\n")
		for i, e := range lines {
			if mode == "plain" {
				fmt.Fprintf(&body, "  show(%s) === show(v_%s),\n", e, cases[i].kind.name)
			} else {
				fmt.Fprintf(&body, "  %s === v_%s,\n", e, cases[i].kind.name)
			}
		}
		body.WriteString(");\n")
	default:
		body.WriteString("export const main: Main = Do(function* () {\n")
		said := make([]string, len(lines))
		for i, e := range lines {
			body.WriteString(strings.NewReplacer("{i}", strconv.Itoa(i), "{e}", e).Replace(inEffect[mode]) + "\n")
			said[i] = fmt.Sprintf("show(r%d) === show(v_%s)", i, cases[i].kind.name)
		}
		fmt.Fprintf(&body, "  return yield* print(%s);\n});\n", strings.Join(said, ", "))
	}
	text := body.String() + strings.Join(values, "")
	var used []string
	for range 2 { // a helper may need another
		for _, h := range helpers {
			if (strings.Contains(text, h.name+"<") || strings.Contains(text, h.name+"(") || strings.Contains(text, h.name+", ")) && !slices.Contains(used, h.text) {
				used = append(used, h.text)
				text += h.text
			}
		}
	}
	var types []string
	for range 3 {
		for _, d := range declarations {
			rest := strings.ReplaceAll(text, d.text, "")
			if !slices.Contains(types, d.text) && slices.ContainsFunc([]string{"<", ">", ";", ",", " |", " ", "]", "}", ")"}, func(end string) bool { return strings.Contains(rest, d.name+end) }) {
				types = append(types, d.text)
				text += d.text
			}
		}
	}
	return strings.Join(append(append(types, used...), values...), "\n") + "\n" + body.String()
}

// chains lists what is tried: every wrapper on every kind, every pair, and many longer ones.
func chains() []chain {
	rng := rand.New(rand.NewPCG(7, 11))
	var out []chain
	for _, k := range kinds {
		for _, w := range wrappers {
			out = append(out, chain{k, []pair{w}})
		}
	}
	turn := 0
	for _, a := range wrappers {
		for _, b := range wrappers {
			for range 4 {
				out = append(out, chain{kinds[turn%len(kinds)], []pair{a, b}})
				turn++
			}
		}
	}
	for range 2400 {
		steps := make([]pair, 3+rng.IntN(4))
		for i := range steps {
			steps[i] = wrappers[rng.IntN(len(wrappers))]
		}
		out = append(out, chain{kinds[rng.IntN(len(kinds))], steps})
	}
	rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

// combine writes the programs and their expected output into a folder.
func combine(_ string, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("combine needs a folder to write into")
	}
	out, size := args[0], 6
	if len(args) > 1 {
		n, err := strconv.Atoi(args[1])
		if err != nil || n < 1 {
			return fmt.Errorf("combine group size must be a positive integer, got %q", args[1])
		}
		size = n
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	all := chains()
	n := 0
	for group := range slices.Chunk(all, size) {
		mode := modes[n%len(modes)]
		base := filepath.Join(out, fmt.Sprintf("g%05d_%s", n, mode))
		want := strings.TrimSpace(strings.Repeat("true ", len(group))) + "\n"
		if err := os.WriteFile(base+".ts", []byte(program(group, mode)), 0o644); err != nil {
			return err
		}
		if err := os.WriteFile(base+".out", []byte(want), 0o644); err != nil {
			return err
		}
		n++
	}
	fmt.Println(len(all), "chains in", n, "programs")
	return nil
}
