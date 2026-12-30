// Tries to break the compiler with bad and silly source. Nothing here is meant to compile:
// whatever is written, the compiler must say what is wrong in the program's own terms. A crash, a
// "bug in the transpiler", Go that does not build, an internal name, silence or a hang is a defect.
package main

import (
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// mainIs starts the line a program begins to run from.
const mainIs = "export const main: Main = "

// silly lists source that makes no sense in one way or another.
func silly() []string {
	out := []string{
		"", " ", "// nothing here", "/* open", `"open`, "`open ${", "}{)(][", ";;;;;", "=> => =>", "<<<<<<", "@#$%^&*",
		"var x = 1;", "let x = 1; x++;", "class A extends B {}", "function f() { return; }", "for (;;) {}", "while (true) {}",
		"if (1) {} else {}", "switch (x) {}", "try {} catch {}", "throw 1;", "new Date();", "this.x = 1;", "delete a.b;",
		"enum E { A }", "namespace N {}", "declare const x: Int;", "declare function f(): Int;", "interface I {}", "import x = require('y');",
		"export default 1;", "export = 1;", "const [a] = 1;", "const {} = 1;", "const x;", "const x: ;", "const = 1;", "const x = x;",
		"type A = A;\n" + mainIs + "print(1);", "type A = B; type B = A;\n" + mainIs + "print(1);", "type A<T> = A<List<T>>;\n" + mainIs + "print(1);",
		"type A = { a: A };\nconst a: A = { a: a };\n" + mainIs + "print(show(a));", "const f = (): Int => f;\n" + mainIs + "print(f());",
		mainIs + "print();", mainIs + "print(,);", mainIs + "print(1,);", mainIs + "match();", mainIs + "match(1);", mainIs + "match(1, {});",
		mainIs + "list<>();", mainIs + "list<Int, Int>();", mainIs + "Do();", mainIs + "Do(1);", mainIs + "Do(function* () {});",
		mainIs + "Do(function* () { yield; });", mainIs + "Do(function* () { return yield* 1; });", mainIs + "print(1);\n" + mainIs + "print(2);",
		"export const main = 1;", "export const main: Main = 1;\nexport const extra: Main = main;", "const main = 1;", "export const main: Int = 1;",
		mainIs + "print(" + strings.Repeat("(", 3000) + "1" + strings.Repeat(")", 3000) + ");",
		mainIs + "print(1" + strings.Repeat(" + 1", 5000) + ");",
		mainIs + "print(" + strings.Repeat(`"a" + `, 2000) + `"b");`,
		mainIs + "print(" + strings.Repeat("!", 3000) + "true);",
		mainIs + "print(list(" + strings.Repeat("1, ", 19999) + "1).len());",
		mainIs + "print(99999999999999999999999);", mainIs + "print(1e999999);", mainIs + "print(-9223372036854775808);",
		mainIs + `print("\u{110000}");`, mainIs + "print(1/0);",
		"const \U0001d465 = 1;\n" + mainIs + "print(\U0001d465);", "\ufeff" + mainIs + "print(1);",
		`type S = { tag: "a b" } | { tag: "a-b" } | { tag: "a_b" } | { tag: "ü" } | { tag: "" } | { tag: "\"" };` + "\n" +
			`const f = (s: S): Int => match(s).case({ tag: "" }, (_) => 1).else((_) => 0);` + "\n" + mainIs + `print(f({ tag: "a b" }), show(list<S>({ tag: "ü" }, { tag: "a-b" })));`,
		"type T = " + strings.Repeat("List<", 300) + "Int" + strings.Repeat(">", 300) + ";\n" + mainIs + "print(1);",
	}
	var cases, fields, values []string
	for i := range 600 {
		cases = append(cases, fmt.Sprintf(`{ tag: "c%d" }`, i))
	}
	for i := range 400 {
		fields, values = append(fields, fmt.Sprintf("f%d: Int", i)), append(values, fmt.Sprintf("f%d: %d", i, i))
	}
	return append(out,
		"type U = "+strings.Join(cases, " | ")+";\nconst f = (u: U): Int => match(u, { c0: () => 1, _: () => 0 });\n"+mainIs+`print(f({ tag: "c5" }));`,
		"type R = { "+strings.Join(fields, "; ")+" };\nconst r: R = { "+strings.Join(values, ", ")+" };\n"+mainIs+"print(show(r));")
}

// words mean something to Go or to the written program: each must work, or be refused plainly.
var words = strings.Fields(`func chan go defer range select map package struct goto fallthrough int string bool byte error any
	len cap append make new panic recover nil iota init main rt ctx env fmt rune uint float64 comparable clear min max copy close
	print println type interface return var const if else for switch case default break continue constructor prototype __proto__
	toString valueOf hasOwnProperty then await async yield static`)

// named are programs that use a word as one kind of name; {w} is the word.
var named = []pair{
	{"constant", "const {w} = 41;\n" + mainIs + "print({w} + 1);"},
	{"field", "type R = { {w}: Int };\nconst r: R = { {w}: 1 };\n" + mainIs + "print(r.{w}, show(r), r === { ...r });"},
	{"parameter", "const f = ({w}: Int): Int => {w} + 1;\n" + mainIs + "print(f(1));"},
	{"type", "type {w} = { a: Int };\nconst r: {w} = { a: 1 };\n" + mainIs + "print(r.a);"},
	{"case", `type S = { tag: "{w}"; n: Int } | { tag: "other" };` + "\n" + `const f = (s: S): Int => match(s, { "{w}": (x) => x.n, other: () => 0 });` + "\n" + mainIs + `print(f({ tag: "{w}", n: 3 }));`},
	{"generic", "const f = <{w}>(x: {w}): {w} => x;\n" + mainIs + "print(f(1));"},
}

// noise is what a mangled program may have put into it.
var noise = []string{"var", "let", "if", "new", "++", "--", "=", ";", "(", ")", "{", "}", "[", "]", "<", ">", "=>", "?", ":", ",", ".", "!",
	"&&", "|", "&", "as any", "!.", "?.", "??", "...", "null", "undefined", "this", "yield*", "return", "0", "1.5", `""`, "`${", "*", "%", "/"}

// token splits source into pieces worth moving about.
var token = regexp.MustCompile(`(?s)"(?:\\.|[^"\\])*"|` + "`(?:\\\\.|[^`\\\\])*`" + `|//[^\n]*|\w+|\s+|===|!==|=>|\.\.\.|&&|\|\||<=|>=|.`)

// mutate deletes, doubles, swaps and inserts pieces of a program.
func mutate(source string, rng *rand.Rand) string {
	tokens := token.FindAllString(source, -1)
	var solid []int
	for i, t := range tokens {
		if strings.TrimSpace(t) != "" && !strings.HasPrefix(t, "//") {
			solid = append(solid, i)
		}
	}
	if len(solid) < 3 {
		return source + noise[rng.IntN(len(noise))]
	}
	for range []int{1, 1, 1, 2, 3}[rng.IntN(5)] {
		i, j := solid[rng.IntN(len(solid))], solid[rng.IntN(len(solid))]
		switch rng.IntN(6) {
		case 0:
			tokens[i] = ""
		case 1:
			tokens[i] += tokens[i]
		case 2:
			tokens[i] += " " + noise[rng.IntN(len(noise))] + " "
		case 3:
			tokens[i], tokens[j] = tokens[j], tokens[i]
		case 4:
			tokens[i] = tokens[j]
		default:
			tokens[i] = " " + noise[rng.IntN(len(noise))] + " "
		}
	}
	return strings.Join(tokens, "")
}

// variable is what differs between two messages of one kind.
var variable = regexp.MustCompile("\\S*(silly|mutant|name_)\\w*\\.ts|\\d+:\\d+|`[^`]*`|\\d+")

// signs are what in an answer makes it a defect whatever else it says.
var signs = []pair{{"crash", "goroutine "}, {"crash", "panic:"}, {"crash", "fatal error:"}, {"bug in the transpiler", "bug in the transpiler"}, {"Go does not build", "did not build"}}

// judge asks the compiler about one program and says what kind of defect the answer is, if one.
func judge(langc, root, path string) (kindOf, said string, accepted bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, langc, "check", path)
	c.Env = append(os.Environ(), "LANG_ROOT="+root)
	out, err := c.CombinedOutput()
	said = string(out)
	if ctx.Err() != nil {
		return "hang", "no answer in 120 s", false
	}
	for _, s := range signs {
		if strings.Contains(said, s.text) {
			return s.name, cut(said, 500), false
		}
	}
	var errors []string
	for line := range strings.SplitSeq(said, "\n") {
		if _, after, ok := strings.Cut(line, "error: "); ok {
			errors = append(errors, after)
		}
	}
	if err != nil && len(errors) == 0 {
		return "silent", cut(said, 300), false
	}
	for _, line := range errors {
		if leak.MatchString(line) {
			return "internal name", cut(line, 300), false
		}
	}
	return "", "", err == nil
}

// report prints defects grouped by kind, the most frequent first, each with its smallest program.
func report(dir string, groups map[string][]string, limit int) {
	keys := make([]string, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b string) int {
		if d := len(groups[b]) - len(groups[a]); d != 0 {
			return d
		}
		return strings.Compare(a, b)
	})
	size := func(name string) int64 {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			return 0
		}
		return info.Size()
	}
	for _, k := range keys[:min(limit, len(keys))] {
		smallest := slices.MinFunc(groups[k], func(a, b string) int { return int(size(a) - size(b)) })
		fmt.Println(len(groups[k]), smallest, "|", k)
	}
}

// breakIt writes the silly and mangled programs and reports the answers that are defects.
func breakIt(root string, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("break needs a folder to write into")
	}
	out, mutants := args[0], 4000
	if len(args) > 1 {
		n, err := strconv.Atoi(args[1])
		if err != nil {
			return err
		}
		mutants = n
	}
	langc, err := compiler(root)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	var programs []pair
	for i, s := range silly() {
		programs = append(programs, pair{fmt.Sprintf("silly%03d", i), s})
	}
	for _, w := range words {
		for _, t := range named {
			programs = append(programs, pair{"name_" + t.name + "_" + w, strings.ReplaceAll(t.text, "{w}", w)})
		}
	}
	var seeds []string
	for _, pattern := range []string{"examples/matrix/[0-9]*/*.ts", "examples/run/*.ts"} {
		found, err := filepath.Glob(filepath.Join(root, pattern))
		if err != nil {
			return err
		}
		for _, f := range found {
			if info, err := os.Stat(f); err == nil && info.Size() < 3000 {
				seeds = append(seeds, f)
			}
		}
	}
	rng := rand.New(rand.NewPCG(3, 3))
	for i := range mutants {
		data, err := os.ReadFile(seeds[rng.IntN(len(seeds))])
		if err != nil {
			return err
		}
		programs = append(programs, pair{fmt.Sprintf("mutant%05d", i), mutate(string(data), rng)})
	}
	type answer struct {
		kind, said string
		accepted   bool
	}
	answers := make([]answer, len(programs))
	each(len(programs), func(i int) {
		path := filepath.Join(out, programs[i].name+".ts")
		if err := os.WriteFile(path, []byte(programs[i].text), 0o644); err != nil {
			answers[i] = answer{"the tool failed", err.Error(), false}
			return
		}
		k, said, ok := judge(langc, root, path)
		answers[i] = answer{k, said, ok}
	})
	groups := map[string][]string{}
	accepted, defective := 0, 0
	for i, a := range answers {
		if a.accepted {
			accepted++
		}
		if a.kind == "" {
			continue
		}
		defective++
		first := cut(a.said, 200)
		for l := range strings.SplitSeq(a.said, "\n") {
			if strings.Contains(l, "error") || strings.Contains(l, "panic") {
				first = l
				break
			}
		}
		key := a.kind + " | " + cut(variable.ReplaceAllString(first, "_"), 140)
		groups[key] = append(groups[key], programs[i].name+".ts")
	}
	fmt.Println(len(programs), "programs,", accepted, "accepted,", defective, "defective,", len(groups), "kinds")
	report(out, groups, 60)
	return nil
}
