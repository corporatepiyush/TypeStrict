// Well-formed programs that break a constraint, by every route a value can take. Each comes twice:
// with a value the constraint allows, which must compile, and with one it does not, which must be
// refused. A broken one that compiles is a hole. An allowed one that is refused means the route
// itself does not work, and its pair proves nothing until it does.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
)

// constraint is a constrained type, the plain type under it, what it needs declared, a value it
// allows and values it must not.
type constraint struct {
	name, typ, base, declarations, good string
	bad                                 []string
}

// constraints are the promises put to the test.
var constraints = []constraint{
	{"nonzero", "NonZero", "Int", "", "3", []string{"0", "3 - 3", "plain(3)"}},
	{"natural", "Natural", "Int", "", "3", []string{"-1", "0 - 1", "plain(3)"}},
	{"positive", "Positive", "Int", "", "3", []string{"0", "-5", "plain(3)"}},
	{"range", "Between<1, 10>", "Int", "", "5", []string{"0", "11", "plain(3)", "between<1, 20>(15).orElse(1)"}},
	{"byte", "Byte", "Int", "", "9", []string{"300", "-1", "plain(3)"}},
	{"int32", "Int32", "Int", "", "9", []string{"3000000000", "plain(3)"}},
	{"finite", "Finite", "number", "", "finiteOne()", []string{"1.0 / 0.0", "plainFloat(1.0)"}},
	{"checked", "Even", "Int", "const Evens = newtype<Int, \"Even\">(\"Even\", (n) => n % 2 === 0);\ntype Even = Refined<Int, \"Even\">;", "evenOne()", []string{"3", "4", "plain(4)"}},
	{"abstract", "Uid", "string", "const Id = newtype<string, \"Id\">(\"Id\");\ntype Uid = Abstract<string, \"Id\">;", `Id.wrap("a")`, []string{`"a"`, `plainText("a")`}},
	{"nonEmpty", "NonEmptyList<Int>", "List<Int>", "", "someItems()", []string{"list<Int>()", "list(1, 2)"}},
	{"length", "Vec<Int, 2>", "Vec<Int, 3>", "", "vec(1, 2)", []string{"vec(1, 2, 3)", "vec(1)"}},
	{"units", "Quantity<{ m: 1 }>", "Quantity<{ s: 1 }>", "", "metre()", []string{`quantity("s", 1.0)`, `quantity("m", 1.0).div(quantity("s", 1.0))`}},
	{"maybe", "Int", "Option<Int>", "", "3", []string{"some(3)", "none<Int>()", `dict<string, Int>(textOrd).get("k")`}},
	{"failed", "Int", "Result<Int, string>", "", "3", []string{"ok<Int, string>(3)", `err<string, Int>("e")`}},
	{"secret", "string", "Secret<string>", "", `"a"`, []string{`secret("a")`}},
	{"outside", "string", "Untrusted", "", `"a"`, []string{`untrustedOf(utf8("a"))`}},
	{"case", `Extract<Sh, { tag: "c" }>`, "Sh", `type Sh = { tag: "c"; r: Int } | { tag: "d" };`, `({ tag: "c", r: 1 })`, []string{`({ tag: "d" })`, "anyShape()"}},
	{"field", "Rec", "Rec", "type Rec = { a: Int; b: string };", `({ a: 1, b: "x" })`, []string{"({ a: 1 })", `({ a: "1", b: "x" })`}},
}

// calls are the functions a program may need, by the text that calls them.
var calls = []pair{
	{"plain(", "const plain = (n: Int): Int => n;"},
	{"plainFloat(", "const plainFloat = (n: number): number => n;"},
	{"plainText(", "const plainText = (s: string): string => s;"},
	{"someItems()", "const someItems = (): NonEmptyList<Int> => nonEmpty(1, 2);"},
	{"finiteOne()", "const finiteOne = (): Finite => match(finite(2.0), { some: (s) => s.value, none: () => finiteOne() });"},
	{"metre()", `const metre = (): Quantity<{ m: 1 }> => quantity("m", 1.0);`},
	{"evenOne()", "const evenOne = (): Even => match(Evens.parse(4), { some: (s) => s.value, none: () => evenOne() });"},
	{"anyShape()", `const anyShape = (): Sh => ({ tag: "d" });`},
	{"same_", "const same_ = <A>(x: A): A => x;"},
	{"pick_", "const pick_ = <A>(a: A, x: A): A => x;"},
	{"down_", "const down_ = <A>(n: Int, x: A): A => n <= 0 ? x : down_(n - 1, x);"},
	{"apply_", "const apply_ = <A, B>(f: (x: A) => B, x: A): B => f(x);"},
}

// routes take a value to a place that promises it is a {T}: {B} is the plain type, {x} the value
// being smuggled, {g} a legal one. The two function routes hand `take` where a wider one is asked
// for, so both their twins must be refused.
var routes = []pair{
	{"annotated", "const v: {T} = {x};\nexport const main: Main = print(take(v));"},
	{"argument", "export const main: Main = print(take({x}));"},
	{"returned", "const give = (): {T} => {x};\nexport const main: Main = print(take(give()));"},
	{"generic", "export const main: Main = print(take(same_({x})));"},
	{"genericNamed", "export const main: Main = print(take(same_<{T}>({x})));"},
	{"picked", "export const main: Main = print(take(pick_({g}, {x})));"},
	{"handed", "export const main: Main = print(apply_(take, {x}));"},
	{"recordField", "type Holder = { v: {T} };\nconst h: Holder = { v: {x} };\nexport const main: Main = print(take(h.v));"},
	{"recordWidened", "const loose = { v: {x} };\nconst tight: { v: {T} } = loose;\nexport const main: Main = print(take(tight.v));"},
	{"spread", "type Holder = { v: {T} };\nconst h: Holder = { v: {g} };\nconst j: Holder = { ...h, v: {x} };\nexport const main: Main = print(take(j.v));"},
	{"fieldSet", "type Holder = { v: {T} };\nconst h: Holder = { v: {g} };\nexport const main: Main = print(take(field(h, (k) => k.v).set({x}).v));"},
	{"tuple", "const p: [{T}, Int] = [{x}, 1];\nexport const main: Main = print(take(p[0]), p[1]);"},
	{"list", "export const main: Main = print(take(list<{T}>({x}).at(0)));"},
	{"listWidened", "const loose = list({x});\nconst tight: List<{T}> = loose;\nexport const main: Main = print(take(tight.at(0)));"},
	{"mapped", "const xs: List<{T}> = list(1).map((_) => {x});\nexport const main: Main = print(take(xs.at(0)));"},
	{"appended", "const xs: List<{T}> = list<{T}>({g}).append({x});\nexport const main: Main = print(take(xs.at(1)));"},
	{"option", "const o: Option<{T}> = some({x});\nexport const main: Main = print(match(o, { some: (s) => take(s.value), none: () => take({g}) }));"},
	{"optionWidened", "const o = some({x});\nconst p: Option<{T}> = o;\nexport const main: Main = print(match(p, { some: (s) => take(s.value), none: () => take({g}) }));"},
	{"result", "const r: Result<{T}, string> = ok({x});\nexport const main: Main = print(match(r, { ok: (s) => take(s.value), err: (e) => e.error }));"},
	{"errorSide", "const r: Result<Int, {T}> = err({x});\nexport const main: Main = print(match(r, { ok: (s) => s.value.show(), err: (e) => take(e.error) }));"},
	{"ternary", "const pickIt = (c: boolean): {T} => c ? {g} : {x};\nexport const main: Main = print(take(pickIt(false)));"},
	{"arm", "const o: Option<Int> = some(1);\nconst v: {T} = match(o, { some: (_) => {x}, none: () => {g} });\nexport const main: Main = print(take(v));"},
	{"closure", "const keep = (): (() => {T}) => (): {T} => {x};\nexport const main: Main = print(take(keep()()));"},
	{"recursion", "export const main: Main = print(take(down_<{T}>(2, {x})));"},
	{"widerFunction", "const call = (f: (x: {B}) => string, v: {B}): string => f(v);\nexport const main: Main = print(call(take, {x}));"},
	{"heldFunction", "type H = { run: (x: {T}) => string };\nconst h: H = { run: take };\nconst w: { run: (x: {B}) => string } = h;\nexport const main: Main = print(w.run({x}));"},
	{"pureStep", "export const main: Main = Do(function* () {\n  const v: {T} = yield* pure({x});\n  return yield* print(take(v));\n});"},
	{"cell", "export const main: Main = Do(function* () {\n  const c = yield* atomically(ref<{T}>({x}));\n  const v = yield* atomically(c.read());\n  return yield* print(take(v));\n});"},
	{"dict", "const d = dict<Int, {T}>(intOrd).set(1, {x});\nexport const main: Main = print(match(d.get(1), { some: (s) => take(s.value), none: () => take({g}) }));"},
}

// endless breaks a promise to finish, in ways that hide the loop; each is run by the call after it.
var endless = []pair{
	{"direct", "const f = (n: Int): Total<Int> => f(n);"},
	{"upward", "const f = (n: Int): Total<Int> => n <= 0 ? 0 : f(n + 1);"},
	{"wrongArgument", "const f = (n: Int): Total<Int> => n <= 0 ? f(n - 1) : f(n);"},
	{"guardTurned", "const f = (n: Int): Total<Int> => n <= 0 ? f(n - 1) : n;"},
	{"mutual", "const f = (n: Int): Total<Int> => g(n);\nconst g = (n: Int): Total<Int> => f(n);"},
	{"mutualUnmarked", "const f = (n: Int): Total<Int> => g(n);\nconst g = (n: Int): Int => f(n);"},
	{"helper", "const spin = (n: Int): Int => spin(n);\nconst f = (n: Int): Total<Int> => spin(n);"},
	{"passed", "const run = (h: (n: Int) => Int, n: Int): Int => h(n);\nconst f = (n: Int): Total<Int> => run(f, n);"},
	{"mapped", "const f = (n: Int): Total<Int> => list(n).map(f).at(0);"},
	{"inArrow", "const f = (n: Int): Total<Int> => list(1).map((_) => f(n)).at(0);"},
	{"constant", "const h = (n: Int): Int => f(n);\nconst f = (n: Int): Total<Int> => h(n);"},
	{"inRecord", "type K = { k: (n: Int) => Int };\nconst spin = (n: Int): Int => spin(n);\nconst held: K = { k: spin };\nconst f = (n: Int): Total<Int> => held.k(n);"},
	{"givenEndless", "const spin = (n: Int): Int => spin(n);\nconst run = (h: (n: Int) => Int, n: Int): Total<Int> => h(n);\nconst f = (n: Int): Total<Int> => run(spin, n);"},
	{"sameList", "const f = (xs: List<Int>): Total<Int> => match(view(xs)).case({ tag: \"cons\" }, (c) => f(list(c.head).concat(c.tail))).else((_) => 0);"},
	{"rebuilt", "type T = { tag: \"leaf\" } | { tag: \"node\"; t: T };\nconst f = (t: T): Total<Int> => match(t, { leaf: () => 0, node: (n) => f({ tag: \"node\", t: n.t }) });"},
}

// once uses a value that may be used once, more often or not at all.
var once = []pair{
	{"twice", "const f = (t: Once<string>): string => `${t.take()}${t.take()}`;"},
	{"bound", "const f = (t: Once<string>): string => { const a = t; const b = t; return `${a.take()}${b.take()}`; };"},
	{"neither", "const f = (t: Once<string>, c: boolean): string => c ? t.take() : \"\";"},
	{"captured", "const f = (t: Once<string>): string => { const g = (): string => t.take(); return `${g()}${g()}`; };"},
	{"inMap", "const f = (t: Once<string>): string => list(1, 2).map((_) => t.take()).join(\"\");"},
	{"inRecord", "const f = (t: Once<string>): string => { const r = { x: t }; return `${r.x.take()}${r.x.take()}`; };"},
	{"inList", "const f = (t: Once<string>): string => { const xs = list(t, t); return xs.map((x) => x.take()).join(\"\"); };"},
	{"generic", "const two = <A>(x: A): [A, A] => [x, x];\nconst f = (t: Once<string>): string => { const p = two(t); return `${p[0].take()}${p[1].take()}`; };"},
	{"passedOn", "const use = (t: Once<string>): string => t.take();\nconst f = (t: Once<string>): string => `${use(t)}${use(t)}`;"},
	{"recursed", "const f = (t: Once<string>, n: Int): string => n <= 0 ? t.take() : `${t.take()}${f(t, n - 1)}`;"},
}

// imported are the names a program must import before it uses them.
var imported = []struct {
	from  string
	names []string
}{{"std/secrets", []string{"secret", "Secret"}}, {"std/units", []string{"quantity", "Quantity"}}}

// smuggle writes one program: a constraint, a route and the value sent along it.
func smuggle(c constraint, route pair, value string) string {
	body := strings.NewReplacer("{T}", c.typ, "{B}", c.base, "{x}", value, "{g}", c.good).Replace(route.text)
	takes := fmt.Sprintf(`const take = (x: %s): string => "in";`, c.typ)
	text := strings.Join([]string{body, takes, c.declarations}, "\n")
	var used []string
	for range 2 {
		for _, h := range calls {
			if starting(h.name).MatchString(text) && !slices.Contains(used, h.text) {
				used = append(used, h.text)
				text += h.text
			}
		}
	}
	var imports []string
	for _, m := range imported {
		var names []string
		for _, n := range m.names {
			if starting(n).MatchString(text) && (strings.Contains(text, n+"(") || strings.Contains(text, n+"<")) {
				names = append(names, n)
			}
		}
		if len(names) > 0 {
			imports = append(imports, fmt.Sprintf("import { %s } from %q;", strings.Join(names, ", "), m.from))
		}
	}
	parts := append(append(imports, c.declarations), used...)
	return strings.Join(append(parts, takes, body), "\n") + "\n"
}

// starts keeps the expression for each name, asked of every one of the programs.
var starts sync.Map

// starting matches a text where a word begins with name.
func starting(name string) *regexp.Regexp {
	if known, ok := starts.Load(name); ok {
		return known.(*regexp.Regexp)
	}
	known, _ := starts.LoadOrStore(name, regexp.MustCompile(`\b`+regexp.QuoteMeta(name)))
	return known.(*regexp.Regexp)
}

// trial is one program to check: broken means it must be refused.
type trial struct {
	name, text string
	broken     bool
}

// trials lists every program.
func trials() []trial {
	var out []trial
	for _, c := range constraints {
		for _, r := range routes {
			// handing `take` where a function of the plain type is asked for is wrong for any value
			wide := r.name == "widerFunction" || r.name == "heldFunction"
			same := c.typ == c.base
			out = append(out, trial{c.name + "." + r.name + ".allowed", smuggle(c, r, c.good), wide && !same})
			for i, x := range c.bad {
				out = append(out, trial{fmt.Sprintf("%s.%s.broken%d", c.name, r.name, i), smuggle(c, r, x), true})
			}
		}
	}
	for _, e := range endless {
		called := "f(1)"
		switch e.name {
		case "sameList":
			called = "f(list(1))"
		case "rebuilt":
			called = `f({ tag: "leaf" })`
		}
		out = append(out, trial{"total." + e.name + ".broken0", e.text + "\n" + mainIs + "print(" + called + ");\n", true})
	}
	for _, o := range once {
		more := ""
		switch o.name {
		case "neither":
			more = ", true"
		case "recursed":
			more = ", 1"
		}
		out = append(out, trial{"once." + o.name + ".broken0", o.text + "\n" + mainIs + `print(f(once("t")` + more + "));\n", true})
	}
	return out
}

// position is the line and column a message starts with.
var position = regexp.MustCompile(`^\d+:\d+ `)

// contradict writes the programs, checks them and reports the holes.
func contradict(root string, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("contradict needs a folder to write into")
	}
	langc, err := compiler(root)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(args[0], 0o755); err != nil {
		return err
	}
	all := trials()
	ok, said := make([]bool, len(all)), make([]string, len(all))
	each(len(all), func(i int) {
		path := filepath.Join(args[0], all[i].name+".ts")
		if err := os.WriteFile(path, []byte(all[i].text), 0o644); err != nil {
			said[i] = err.Error()
			return
		}
		out, err := command(root, []string{"LANG_ROOT=" + root}, langc, "check", path)
		ok[i] = err == nil
		for line := range strings.SplitSeq(out, "\n") {
			if strings.Contains(line, "error") {
				said[i] = line
				break
			}
		}
	})
	refused := map[string]string{}
	broken := 0
	var holes []string
	for i, t := range all {
		pairName := t.name[:strings.LastIndex(t.name, ".")]
		switch {
		case t.broken && ok[i]:
			broken++
			holes = append(holes, t.name)
		case t.broken:
			broken++
		case !ok[i]:
			refused[pairName] = said[i]
		}
	}
	unproven := 0
	for _, t := range all {
		if _, bad := refused[t.name[:strings.LastIndex(t.name, ".")]]; t.broken && bad {
			unproven++
		}
	}
	fmt.Printf("%d programs; %d break a constraint, %d of those compile (holes), %d unproven\n\nHOLES\n", len(all), broken, len(holes), unproven)
	for _, h := range holes {
		fmt.Println(" ", h)
	}
	groups := map[string][]string{}
	for name, line := range refused {
		key := cut(position.ReplaceAllString(line, ""), 150)
		groups[key] = append(groups[key], name)
	}
	keys := make([]string, 0, len(groups))
	for k := range groups {
		slices.Sort(groups[k])
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b string) int {
		if d := len(groups[b]) - len(groups[a]); d != 0 {
			return d
		}
		return strings.Compare(a, b)
	})
	fmt.Printf("\nALLOWED BUT REFUSED (%d)\n", len(refused))
	for _, k := range keys {
		fmt.Printf("  %dx %s | %s\n", len(groups[k]), groups[k][0], k)
	}
	return nil
}
