// Command check runs the probes behind docs/safety.md and docs/typescript-types.md: each case
// must still be accepted, refused or fail at run time as the documents record.
//
//	go run ./check [suite...]                from docs/probes; no suite means every safety suite
//	go run ./check types                     the examples of docs/typescript-types.md
//	go run ./check typelimits TSC [--slow]   where the TypeScript checker gives up
//
// The suites need the tools they probe: ghc, idris2, ocaml, purs, rustc, golangci-lint, node
// and `npm install` in safety/typescript.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// status turns false when any case is not as recorded.
var status = true

// report prints one line for a case.
func report(ok bool, what string) {
	if ok {
		fmt.Println("ok   " + what)
		return
	}
	fmt.Println("FAIL " + what)
	status = false
}

// run runs a command in a folder and gives all it printed.
func run(dir, name string, args ...string) (string, bool) {
	c := exec.Command(name, args...)
	c.Dir = dir
	out, err := c.CombinedOutput()
	if err != nil && len(out) == 0 {
		return err.Error(), false
	}
	return string(out), err == nil
}

// head is the first n lines of a text.
func head(text string, n int) string {
	lines := strings.SplitN(text, "\n", n+1)
	return strings.Join(lines[:min(n, len(lines))], "\n")
}

// expectation is one case: a file, what happens to it, and words the output must hold.
type expectation struct{ file, outcome, text string }

// check reports a case against what was seen.
func (e expectation) check(label, got, log string) {
	ok := got == e.outcome && strings.Contains(log, e.text)
	report(ok, label+e.file+": "+e.text)
	if !ok {
		fmt.Printf("     got %s\n%s\n", got, head(log, 6))
	}
}

// temp makes a folder for build output and gives the way to remove it.
func temp() (string, func()) {
	dir, err := os.MkdirTemp("", "probe-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return dir, func() { os.RemoveAll(dir) }
}

// rejected checks the Go programs that must fail.
func rejected(root string) {
	for _, e := range []expectation{
		{file: "ifacegeneric", text: "interface method must have no type parameters"},
		{file: "polyrec", text: "instantiation cycle"},
		{file: "hkt", text: "F is not a generic type"},
		{file: "genlit", text: "function type must have no type parameters"},
		{file: "comparable", text: "F does not satisfy comparable"},
		{file: "funceq", text: "comparing uncomparable type main.F"},
		{file: "deep", text: "stack overflow"},
		{file: "tailcall", text: "stack overflow"},
		{file: "deeprecover", text: "fatal error: stack overflow"},
		{file: "gopanic", text: "panic: child exn"},
	} {
		log, ok := run(filepath.Join(root, "rejected"), "go", "run", e.file+"/main.go")
		e.outcome = "fails"
		got := "fails"
		if ok {
			got = "runs"
		}
		e.check("", got, log)
	}
}

// goFailures checks that Go compiles each failure and shows it only at run time.
func goFailures(root string) {
	dir := filepath.Join(root, "safety")
	vet, ok := run(dir, "go", "vet", "./go")
	report(ok, "go vet "+vet)
	out, ran := run(dir, "go", "run", "./go")
	if !ran {
		report(false, "go run ./go\n"+head(out, 6))
	}
	for _, want := range []string{"nil pointer", "index out of range", "interface conversion", "nil map", "divide by zero",
		"closed channel", "use after close    run-time error: true", "silently did nothing",
		"got 0", "wrapped to -2147483648", "positive = 0", "1000 increments gave"} {
		report(strings.Contains(out, want), "go: "+want)
	}
}

// ocaml checks the OCaml cases, then that every warning fatal refuses two of them.
func ocaml(root string) {
	dir := filepath.Join(root, "safety", "ocaml")
	for _, e := range []expectation{
		{"partial", "0", "partial-match"}, {"gadt", "0", "true"}, {"gadt_bad", "fail", "int expr"},
		{"absent", "fail", "string option"}, {"index", "fail", "index out of bounds"}, {"ignored", "0", "non-unit-statement"},
		{"discard", "0", "carried on silently"}, {"overflow", "0", "-4611686018427387904"}, {"divzero", "fail", "Division_by_zero"},
		{"invariant", "fail", "Percent.t"}, {"state", "fail", "File.closed"}, {"reuse", "0", "READ AFTER CLOSE"},
		{"effect", "fail", "Unhandled"}, {"race", "0", "2000000 increments gave"}, {"loop", "0", "type-checked"},
		{"ffi", "0", "false foreign type was accepted"},
	} {
		log, ok := run(dir, "ocaml", e.file+".ml")
		got := "fail"
		if ok {
			got = "0"
		}
		e.check("ocaml ", got, log)
	}
	for _, f := range []string{"partial", "ignored"} {
		_, ok := run(dir, "ocaml", "-warn-error", "+a", f+".ml")
		report(!ok, "strict "+f+" rejected")
	}
}

// compiled builds a case and, when it builds, runs it: the log is of whichever happened last.
func compiled(dir, program string, compiler string, args ...string) (got, log string) {
	log, ok := run(dir, compiler, args...)
	if _, err := os.Stat(program); !ok || err != nil {
		return "rejected", log
	}
	log, _ = run(dir, program)
	return "runs", log
}

// haskell checks the Haskell cases.
func haskell(root string) {
	dir := filepath.Join(root, "safety", "haskell")
	out, done := temp()
	defer done()
	for _, c := range []struct {
		expectation
		flags string
	}{
		{expectation{"absent", "rejected", "Couldn't match type"}, ""},
		{expectation{"index", "runs", "index too large"}, ""},
		{expectation{"partial", "runs", "Non-exhaustive patterns"}, ""},
		{expectation{"partial", "rejected", "not matched"}, "-Werror=incomplete-patterns"},
		{expectation{"gadtbad", "rejected", "Couldn't match type"}, ""},
		{expectation{"ignored", "runs", "carried on"}, ""},
		{expectation{"ignored", "rejected", "unused-do-bind"}, "-Wall -Werror"},
		{expectation{"overflow", "runs", "-9223372036854775808"}, ""},
		{expectation{"divzero", "runs", "divide by zero"}, ""},
		{expectation{"invariant", "rejected", "out of scope"}, ""},
		{expectation{"reuse", "runs", "READ AFTER CLOSE"}, ""},
		{expectation{"linearok", "runs", "closed data"}, ""},
		{expectation{"linear", "rejected", "multiplicity"}, ""},
		{expectation{"race", "runs", "4000000 increments gave"}, "-threaded -rtsopts -with-rtsopts=-N4"},
		{expectation{"stmio", "rejected", "STM a"}, ""},
		{expectation{"pureio", "rejected", "IO Int"}, ""},
		{expectation{"loop", "runs", "type-checked"}, ""},
		{expectation{"ffi", "runs", "false foreign type was accepted"}, ""},
	} {
		program := filepath.Join(out, c.file+".bin")
		os.Remove(program)
		args := append([]string{"-v0", "-fforce-recomp"}, strings.Fields(c.flags)...)
		got, log := compiled(dir, program, "ghc", append(args, "-outputdir", filepath.Join(out, c.file), "-o", program, c.file+".hs")...)
		c.check("haskell ", got, log)
	}
}

// idris checks the Idris 2 cases.
func idris(root string) {
	dir := filepath.Join(root, "safety", "idris")
	out, done := temp()
	defer done()
	for _, e := range []expectation{
		{"absent", "rejected", "Mismatch"}, {"index", "rejected", "Can't find an implementation"},
		{"partialcase", "rejected", "not covering"}, {"gadtbad", "rejected", "Mismatch between: Bool and Int"},
		{"ignored", "rejected", "Mismatch between: Either String () and ()"}, {"discard", "runs", "carried on silently"},
		{"overflow", "runs", "-9223372036854775808"}, {"divzero", "runs", "Unhandled input"},
		{"divtotal", "runs", "Unhandled input"}, {"invariant", "rejected", "IsSucc"}, {"reuseok", "runs", "closed data"},
		{"reuse", "rejected", "2 uses of linear name h"}, {"divproofok", "runs", "25"}, {"divproof", "rejected", "IsSucc 0"},
		{"nonterm", "rejected", "not total"}, {"loop", "runs", "type-checked"}, {"pureio", "rejected", "Monad"},
		{"race", "runs", "2000000 increments gave"}, {"believe", "runs", "a false type was accepted"},
		{"ffi", "runs", "false foreign type was accepted"},
	} {
		build := filepath.Join(out, e.file)
		got, log := compiled(dir, filepath.Join(build, "exec", e.file), "idris2", "--no-color", "--build-dir", build, "-o", e.file, e.file+".idr")
		e.check("idris ", got, log)
	}
}

// purescript checks the PureScript cases, which use no libraries.
func purescript(root string) {
	dir := filepath.Join(root, "safety", "purescript")
	out, done := temp()
	defer done()
	for _, e := range []expectation{
		{"Absent", "rejected", "Could not match type"}, {"PartialCase", "rejected", "cover all inputs"},
		{"Row", "rejected", "lacks required label"}, {"Invariant", "rejected", "Unknown data constructor"},
		{"Effects", "rejected", "Could not match type"}, {"Reuse", "runs", "READ AFTER CLOSE"},
		{"Loop", "runs", ""}, {"Ffi", "runs", "number came back"},
	} {
		args := []string{"compile", e.file + ".purs"}
		if e.file == "Invariant" {
			args = append(args, "Positive.purs")
		}
		target := filepath.Join(out, e.file)
		log, ok := run(dir, "purs", append(args, "-o", target)...)
		got := "rejected"
		if ok {
			got = "runs"
			if e.text != "" {
				log, _ = run(dir, "node", "--input-type=module", "-e", "(await import('file://"+target+"/"+e.file+"/index.js')).main()")
			}
		}
		e.check("purescript ", got, log)
	}
}

// rust checks the Rust cases, some with a Clippy rule switched on.
func rust(root string) {
	dir := filepath.Join(root, "safety", "rust")
	out, done := temp()
	defer done()
	clippy := func(rule string) []string { return []string{"clippy-driver", "-Dclippy::" + rule} }
	for _, c := range []struct {
		expectation
		with []string
	}{
		{expectation{"absent", "rejected", "E0308"}, nil}, {expectation{"partial", "rejected", "E0004"}, nil},
		{expectation{"ignored", "runs", "carried on"}, nil}, {expectation{"index", "runs", "index out of bounds"}, nil},
		{expectation{"overflow", "runs", "attempt to add with overflow"}, nil},
		{expectation{"overflow", "runs", "-2147483648"}, []string{"rustc", "-O"}},
		{expectation{"divzero", "runs", "divide by zero"}, nil}, {expectation{"unwrap", "runs", "called"}, nil},
		{expectation{"invariant", "rejected", "E0603"}, nil}, {expectation{"defaulthole", "runs", "positive = 0"}, nil},
		{expectation{"reuse", "rejected", "E0382"}, nil}, {expectation{"reuseok", "runs", "data"}, nil},
		{expectation{"race", "rejected", "E0499"}, nil}, {expectation{"raceok", "runs", "2"}, nil},
		{expectation{"loopf", "runs", "type-checked"}, nil}, {expectation{"ffi", "runs", "false foreign type was accepted"}, nil},
		{expectation{"ffiforbid", "rejected", "unsafe"}, nil},
		{expectation{"index", "rejected", "indexing may panic"}, clippy("indexing_slicing")},
		{expectation{"overflow", "rejected", "arithmetic operation"}, clippy("arithmetic_side_effects")},
		{expectation{"divzero", "rejected", "arithmetic operation"}, clippy("arithmetic_side_effects")},
		{expectation{"unwrap", "rejected", "unwrap()"}, clippy("unwrap_used")},
		{expectation{"ignored", "rejected", "non-binding"}, clippy("let_underscore_must_use")},
	} {
		compiler, flags := "rustc", []string(nil)
		if c.with != nil {
			compiler, flags = c.with[0], c.with[1:]
		}
		program := filepath.Join(out, c.file)
		os.Remove(program)
		args := append([]string{"--edition", "2024"}, flags...)
		got, log := compiled(dir, program, compiler, append(args, "-o", program, c.file+".rs")...)
		c.check("rust ", got, log)
	}
}

// golint checks what golangci-lint reports on Go's failures, and what it misses.
func golint(root string) {
	dir := filepath.Join(root, "safety", "golint")
	_, ok := run(dir, "go", "vet", "./...")
	report(ok, "golint: go vet")
	log, _ := run(dir, "golangci-lint", "run", "-c", ".golangci.yml", "./...")
	for _, want := range []string{"(errcheck)", "(exhaustive)", "(gochecksumtype)", "(exhaustruct)", "(gosec)", "nilness: nil dereference"} {
		report(strings.Contains(log, want), "lint reports "+want)
	}
	// nil through a call, index out of range, addition overflow, divide by zero
	for _, gap := range []string{"find().Name", "println(xs[i])", "add(1<<31-1, 1)", "d * 1"} {
		report(!strings.Contains(log, gap), "lint misses "+gap)
	}
}

// line reports whether a text has exactly this line.
func line(text, want string) bool {
	return strings.Contains("\n"+text, "\n"+want+"\n")
}

// boundary sends hostile input through Go, Rust's serde and Idris 2.
func boundary(root string) {
	dir := filepath.Join(root, "safety", "boundary")
	out, done := temp()
	defer done()
	golang, ok := run(filepath.Join(dir, "go"), "go", "run", ".")
	if !ok {
		report(false, "go run\n"+head(golang, 6))
	}
	cargo := exec.Command("cargo", "run", "--offline", "-q")
	cargo.Dir, cargo.Env = filepath.Join(dir, "rust"), append(os.Environ(), "CARGO_TARGET_DIR="+filepath.Join(out, "cargo"))
	rs, err := cargo.Output()
	if err != nil {
		report(false, "cargo run: "+err.Error())
	}
	idr := ""
	if _, ok := run(dir, "idris2", "--no-color", "--build-dir", filepath.Join(out, "i"), "-o", "parse", "idris/parse.idr"); ok {
		idr, _ = run(dir, filepath.Join(out, "i", "exec", "parse"))
	}
	for _, w := range [][3]string{
		{golang, "  hardened   accepted port=0", "go"}, {golang, "  pointer    rejected", "go"},
		{string(rs), "missing field: rejected", "serde"}, {string(rs), "breaks invariant: rejected", "serde"},
		{string(rs), "breaks invariant: default accepted port=0", "serde"}, {string(rs), "unknown field: default accepted port=1", "serde"},
		{idr, "listening on 8080", "idris"}, {idr, `rejected "0"`, "idris"},
	} {
		report(line(w[0], w[1]), w[2]+": "+w[1])
	}
	_, compiledSkip := run(dir, "idris2", "--no-color", "--build-dir", filepath.Join(out, "s"), "--check", "idris/skip.idr")
	report(!compiledSkip, "idris: unchecked construction rejected")
}

// typed checks a TypeScript file with the probes' own tsc and, if accepted, runs it.
func typed(dir, file string, flags ...string) (got, log string) {
	args := append([]string{"--no-install", "tsc", "--ignoreConfig", "--noEmit", "--strict", "--noUncheckedIndexedAccess"}, flags...)
	log, ok := run(dir, "npx", append(args, "--target", "es2024", "--module", "nodenext", file)...)
	if !ok {
		return "rejected", log
	}
	log, _ = run(dir, "node", file)
	return "runs", log
}

// typescript checks the TypeScript cases.
func typescript(root string) {
	dir := filepath.Join(root, "safety", "typescript")
	for _, e := range []expectation{
		{"sum", "rejected", "never"}, {"sum_plain", "runs", "silently did nothing"}, {"private", "rejected", "TS2673"},
		{"private_cast", "runs", "positive = 0"}, {"private_cast_class", "runs", "threw TypeError"}, {"parametric", "runs", "id(1) = 2"},
		{"typeclass", "rejected", "TS2345"}, {"hkt_direct", "rejected", "TS2315"}, {"hkt_encoded", "rejected", "TS2322"},
		{"row", "rejected", "TS2741"}, {"row_hole", "runs", "age is a string"}, {"gadt_build", "rejected", "TS2345"},
		{"gadt_narrow", "rejected", "TS2322"}, {"gadt_encoded", "runs", "eval = true"}, {"effect", "runs", "side effect"},
		{"effect_opaque", "rejected", "TS2739"}, {"effect_opaque_hole", "runs", "I/O inside an opaque STM"},
		{"stm", "runs", "I/O inside a transaction"}, {"refine", "runs", "port = -1"}, {"refine_runtime", "runs", "listening on -1"},
		{"refine_literal", "rejected", "TS2345"}, {"index_tuple", "rejected", "TS2493"}, {"index_array", "rejected", "TS2322"},
		{"index_length", "runs", "type-checked 3"}, {"index_check", "rejected", "TS2322"}, {"index_bang", "runs", "y = undefined"},
		{"dependent", "runs", "zipped lengths 2 3"}, {"dependent_literal", "rejected", "TS2345"}, {"linear_direct", "runs", "READ AFTER CLOSE"},
		{"linear_method", "rejected", "TS2339"}, {"linear_method_ok", "runs", "data"}, {"linear_method_alias", "runs", "READ AFTER CLOSE"},
		{"totality", "runs", "type-checked"}, {"variance", "runs", "is not a function"},
		{"boundary", "runs", "missing field: parser rejects"}, {"boundary", "runs", "duplicate key: parser takes 2"},
		{"vec_generic", "rejected", "TS2345"}, {"vec_guard", "runs", "zipped"},
	} {
		got, log := typed(dir, e.file+".ts")
		e.check("typescript ", got, log)
	}
}

// selecting writes a SELECT of n columns and its schema, to find where the checker gives up.
func selecting(dir string, n int) error {
	cols, fields := make([]string, n), make([]string, n)
	for i := range n {
		cols[i], fields[i] = fmt.Sprintf("c%d", i), fmt.Sprintf("c%d: number", i)
	}
	text := fmt.Sprintf(`import type { Validate, Row } from "./engine.ts";
type DB = { t: { %s } };
declare function q<Q extends string>(s: Q & Validate<Q, DB>): Row<Q, DB>;
const last: number = q("SELECT %s FROM t").c%d;
export { last };
`, strings.Join(fields, "; "), strings.Join(cols, ", "), n-1)
	return os.WriteFile(filepath.Join(dir, fmt.Sprintf("n%d.ts", n)), []byte(text), 0o644)
}

// sqlEngine checks the type-level SQL engine: what it rejects, what slips past, where it stops.
func sqlEngine(root string) {
	dir := filepath.Join(root, "safety", "typescript", "sql")
	for _, e := range []expectation{
		{"ok", "runs", `[{"name":"ada","age":36}] types ada 36`}, {"bad_column", "rejected", "unknown column emial"},
		{"bad_table", "rejected", "unknown table accounts"}, {"bad_type", "rejected", "type mismatch"},
		{"bad_param", "rejected", "parameter of type 'number'"}, {"bad_missing", "rejected", "Expected 2 arguments"},
		{"bad_syntax", "rejected", "expected SELECT"}, {"runtime_string", "rejected", "must be a literal"},
		{"cast_escape", "runs", "[{},{}]"}, {"lying_engine", "runs", "name is undefined"}, {"eval_ok", "runs", "evaluated 2 1 1 0"},
		{"eval_wrong", "rejected", `"bob"`}, {"typestate", "rejected", "does not exist on type 'Closed'"},
		{"typestate_saved", "runs", "READ AFTER CLOSE"}, {"script_ok", "runs", "accepted 5"},
		{"script_alias", "rejected", "read after close: b"}, {"script_runtime", "rejected", "operations must be literals"},
	} {
		got, log := typed(dir, e.file+".ts", "--allowImportingTsExtensions")
		e.check("sql/", got, log)
	}
	out, done := temp()
	defer done()
	engine, err := os.ReadFile(filepath.Join(dir, "engine.ts"))
	if err == nil {
		err = os.WriteFile(filepath.Join(out, "engine.ts"), engine, 0o644)
	}
	for _, n := range []int{1000, 1100} {
		if err == nil {
			err = selecting(out, n)
		}
	}
	if err != nil {
		report(false, err.Error())
		return
	}
	tsc := filepath.Join(root, "safety", "typescript", "node_modules", ".bin", "tsc")
	check := func(file string) (string, bool) {
		return run(out, tsc, "--ignoreConfig", "--noEmit", "--strict", "--noUncheckedIndexedAccess", "--allowImportingTsExtensions",
			"--target", "es2024", "--module", "nodenext", filepath.Join(out, file))
	}
	_, ok := check("n1000.ts")
	report(ok, "sql: 1000 columns check")
	log, _ := check("n1100.ts")
	report(strings.Contains(log, "TS2589"), "sql: 1100 columns exceed the recursion limit")
}

// slice checks the TypeScript-to-Go slice and the protocol probes.
func slice(root string) {
	dir := filepath.Join(root, "slice")
	modules := filepath.Join(root, "safety", "typescript", "node_modules")
	tsc := filepath.Join(modules, "@typescript", "typescript-darwin-arm64", "lib", "tsc")
	if err := os.MkdirAll(filepath.Join(dir, "out"), 0o755); err != nil {
		report(false, err.Error())
		return
	}
	// emit writes the Go of a sample into out/main.go.
	emit := func(sample string) bool {
		c := exec.Command("go", "run", ".", tsc, sample)
		c.Dir = dir
		code, err := c.Output()
		return err == nil && os.WriteFile(filepath.Join(dir, "out", "main.go"), code, 0o644) == nil
	}
	for _, d := range []string{"sample", "sample-unicode"} {
		same := false
		if emit(d) {
			golang, ok1 := run(dir, "go", "run", "./out")
			node, ok2 := run(dir, "node", d+"/main.ts")
			same = ok1 && ok2 && golang == node
		}
		report(same, d+": Go output matches Node")
	}
	emit("sample")
	for _, c := range [][2]string{{"sample-banned", "not allowed: `as` assertion"}, {"sample-wrong", "TS2322"}} {
		log, ok := run(dir, "go", "run", ".", tsc, c[0])
		report(!ok && strings.Contains(log, c[1]), c[0]+" refused")
	}
	api, _ := run(filepath.Join(root, "tsapi"), "go", "run", ".", tsc)
	report(strings.Contains(api, "type of area = (s: Shape) => number"), "Go client reads types")
	node, _ := run(filepath.Join(root, "tsapi", "semantics"), "node", "a.ts")
	careful, _ := run(filepath.Join(root, "tsapi"), "go", "run", "./semantics/careful")
	left, right := strings.Split(node, "\n"), strings.Split(careful, "\n")
	differing := max(len(left), len(right)) - min(len(left), len(right))
	for i := range min(len(left), len(right)) {
		if left[i] != right[i] {
			differing++
		}
	}
	report(differing == 1, "careful Go matches Node except key order")
	tscjs := filepath.Join(modules, ".bin", "tsc")
	for _, c := range [][2]string{{"override", "TS2322"}, {"both", "TS2322"}, {"reviver", ""}} {
		log, _ := run(dir, tscjs, "--ignoreConfig", "--noEmit", "--strict", "--target", "es2024", "--module", "nodenext", "checks/json/"+c[0]+".ts")
		if c[1] == "" {
			report(log == "", "JSON.parse "+c[0]+": still any")
		} else {
			report(strings.Contains(log, c[1]), "JSON.parse "+c[0]+": "+c[1])
		}
	}
	rows, _ := run(dir, "go", "run", ".", tsc, "checks/sqlrow", "-rows")
	report(line(rows, "row field age: number"), "checker resolves the SQL row type")
	ban, _ := run(dir, "go", "run", ".", tsc, "checks/sqlrow", "-ban", filepath.Join(dir, "checks", "sqlrow", "engine.ts"))
	report(strings.Count(ban, "not allowed") == 9, "subset rule refuses the SQL engine (9 uses)")
	second := func(text string) string {
		if f := strings.Fields(text); len(f) > 1 {
			return f[1]
		}
		return ""
	}
	js, _ := run(dir, "node", "checks/numbers/a.ts")
	gn, _ := run(dir, "go", "run", "./checks/numbers")
	report(second(js) == "Infinity" && second(gn) == "+Inf", "1/0 prints differently")
}

// blocks finds the examples of a Markdown document.
var blocks = regexp.MustCompile("(?ms)^```ts\n(.*?)^```")

// helpers are the two names the reference's examples may use.
const helpers = "type Equal<A, B> = (<G>() => G extends A ? 1 : 2) extends (<G>() => G extends B ? 1 : 2) ? true : false;\n" +
	"type Expect<T extends true> = T;\n"

// types compiles every example of docs/typescript-types.md. A line under `// @ts-expect-error`
// must be refused; everything else must be accepted.
func types(root string) {
	docs := filepath.Dir(root)
	text, err := os.ReadFile(filepath.Join(docs, "typescript-types.md"))
	if err != nil {
		report(false, err.Error())
		return
	}
	out, done := temp()
	defer done()
	files := []string{filepath.Join(out, "helpers.d.ts")}
	err = os.WriteFile(files[0], []byte(helpers), 0o644)
	doc := string(text)
	for _, m := range blocks.FindAllStringSubmatchIndex(doc, -1) {
		path := filepath.Join(out, fmt.Sprintf("line%d.ts", strings.Count(doc[:m[0]], "\n")+1))
		if err == nil {
			err = os.WriteFile(path, []byte(doc[m[2]:m[3]]+"export {};\n"), 0o644)
		}
		files = append(files, path)
	}
	if err != nil {
		report(false, err.Error())
		return
	}
	tsc := filepath.Join(root, "safety", "typescript", "node_modules", ".bin", "tsc")
	log, ok := run(out, tsc, append([]string{"--ignoreConfig", "--noEmit", "--strict", "--target", "es2024", "--module", "nodenext"}, files...)...)
	log = regexp.MustCompile(`\S*/(line\d+\.ts)`).ReplaceAllString(log, "$1")
	fmt.Print(log[:min(len(log), 6000)])
	report(ok, fmt.Sprintf("%d blocks, %d expected refusals", len(files)-1, strings.Count(doc, "@ts-expect-error")))
}

// suites are the safety probes in the order they are run.
var suites = []struct {
	name string
	run  func(string)
}{
	{"go", goFailures}, {"ocaml", ocaml}, {"haskell", haskell}, {"idris", idris}, {"purescript", purescript},
	{"rust", rust}, {"golint", golint}, {"boundary", boundary}, {"typescript", typescript}, {"sql", sqlEngine},
	{"slice", slice}, {"rejected", rejected},
}

// main runs the suites named, or every one.
func main() {
	root, err := os.Getwd()
	if err == nil {
		if _, missing := os.Stat(filepath.Join(root, "safety")); missing != nil {
			err = fmt.Errorf("run this from docs/probes")
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	args := os.Args[1:]
	switch {
	case len(args) > 0 && args[0] == "types":
		types(root)
	case len(args) > 1 && args[0] == "typelimits":
		typelimits(args[1], len(args) > 2 && args[2] == "--slow")
	default:
		wanted := map[string]bool{}
		for _, a := range args {
			wanted[a] = true
		}
		for _, s := range suites {
			if len(wanted) == 0 || wanted[s.name] {
				delete(wanted, s.name)
				s.run(root)
			}
		}
		for unknown := range wanted {
			report(false, "no suite called "+unknown)
		}
	}
	if !status {
		os.Exit(1)
	}
}
