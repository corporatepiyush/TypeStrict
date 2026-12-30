// The compiler: the TypeScript checker with the language's library only, then the language's
// rules, then Go, in two stages.
//
// Usage, from lang/ (or as `langc` once built):
//
//	go run ./compiler check file.ts              say whether the program is accepted
//	go run ./compiler build file.ts              print the Go written for it
//	go run ./compiler run file.ts [arguments]    build and run it; it reaches the current folder
//	go run ./compiler test file.ts               run the tests the file exports
//	go run ./compiler profile file.ts [args]     run it five times and keep file.pgo beside it
//	go run ./compiler advise file.ts             say what could be written to run faster
//
// Exit status: 0 done, 1 the program is refused, does not build or failed, 2 wrong usage.
//
// Environment, read by the compiler:
//
//	LANG_ROOT         the lang/ folder (default ".")
//	OPT               which optimisations: unset is all; else any of stmt,fuse,loops,refine,
//	                  or none
//	OPT_REPORT=1      say how many updates are made in place
//	REFINE_EXPLAIN=1  say why each remaining copy of a list is made
//	LANG_TIMINGS=1    how long each stage of compiling took
//	LANG_DEBUG=1      keep the symbol table and debugging data in the program built
//	TSC               the TypeScript checker to use instead of node_modules'
//	GOGC              the collector target (default 400 here, 200 for the checker)
//
// Environment, read by a program that is run:
//
//	LANG_LISTEN       address its servers listen on (default 127.0.0.1)
//	LANG_STATS=1      time, allocations and collections, at the end
//	LANG_CPUPROFILE   write a CPU profile to this file
//	LANG_MEMPROFILE   write an allocation profile to this file
//	LANG_TIMELIMIT    stop after this many seconds, with status 124
//	GOGC              its collector target (default 200)
package main

import (
	"crypto/sha256"
	"fmt"
	"go/format"
	"lang/refine"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
)

// main runs the `check`, `build`, `run`, `profile` and `advise` commands.
func main() {
	runs := len(os.Args) > 2 && (os.Args[1] == "run" || os.Args[1] == "profile" || os.Args[1] == "test") // the rest is the program's
	if !runs && (len(os.Args) != 3 || os.Args[1] != "check" && os.Args[1] != "build" && os.Args[1] != "advise") {
		fmt.Fprintln(os.Stderr, "usage: compiler check|build|advise file.ts, or run|test|profile file.ts [arguments]")
		os.Exit(2)
	}
	if !strings.HasSuffix(os.Args[2], ".ts") {
		fmt.Printf("error: a program is a `.ts` file, not %s\n", os.Args[2])
		os.Exit(1)
	}
	// A compiler lives for under a second: collecting garbage a fifth as often is a tenth
	// less time, for some memory. GOGC overrides.
	if os.Getenv("GOGC") == "" {
		debug.SetGCPercent(400)
	}
	root := os.Getenv("LANG_ROOT")
	if root == "" {
		root = "."
	}
	root, err := filepath.Abs(root)
	check(err)
	opt := optimisations(os.Getenv("OPT"))
	opt.report = os.Args[1] == "advise" || os.Getenv("OPT_REPORT") != ""
	opt.test = os.Args[1] == "test"
	code, errors := compile(root, os.Args[2], os.Args[1] == "advise", opt)
	if len(errors) > 0 {
		fmt.Println(strings.Join(withSource(os.Args[2], errors), "\n"))
		os.Exit(1)
	}
	switch os.Args[1] {
	case "check": // the Go is compiled too, so what is accepted here builds
		dir, err := os.MkdirTemp("", "lang-check-")
		check(err)
		defer os.RemoveAll(dir)
		goCheck(root, dir, code, opt)
		fmt.Println("accepted")
	case "build":
		formatted, err := format.Source(code)
		check(err)
		os.Stdout.Write(formatted)
	case "run", "profile", "test":
		dir := runFolder(root, os.Args[2])
		check(os.MkdirAll(dir, 0o755))
		program := filepath.Join(dir, "program")
		goBuild(root, dir, code, program)
		// The program runs where the caller is: that directory is all it can reach.
		if os.Args[1] == "profile" {
			profile(program, dir, profileOf(os.Args[2]), os.Args[3:])
			return
		}
		cmd := exec.Command(program, os.Args[3:]...)
		stderr := &crashes{out: os.Stderr}
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, stderr
		runErr := cmd.Run()
		stderr.finish()
		if runErr != nil {
			// C17: propagate documented timeout exit code (124) and other specific child exit codes.
			if exit, ok := runErr.(*exec.ExitError); ok && exit.ExitCode() == 124 {
				os.Exit(124)
			}
			os.Exit(1)
		}
	}
}

// runFolder is where `run` builds a program: named for the file and for where it is, so that two of
// a name do not meet, and apart from everything else kept in .build.
func runFolder(root, file string) string {
	full, err := filepath.Abs(file)
	check(err)
	name := strings.TrimSuffix(filepath.Base(file), ".ts")
	return filepath.Join(root, ".build", "run", fmt.Sprintf("%s-%.4x", name, sha256.Sum256([]byte(full))))
}

// goBuild compiles the written program. Failing here is the transpiler's fault.
// profile runs a program five times under Go's CPU profiler and merges what was seen into the
// file the next build reads: one short run gives too few samples to guide anything.
func profile(program, dir, into string, arguments []string) {
	merge := []string{"tool", "pprof", "-proto", program}
	for i := range 5 {
		taken := filepath.Join(dir, fmt.Sprintf("cpu%d.pprof", i))
		cmd := exec.Command(program, arguments...)
		stderr := &crashes{out: os.Stderr}
		cmd.Stdin, cmd.Stderr = os.Stdin, stderr
		if i == 0 { // the program's output once, not five times
			cmd.Stdout = os.Stdout
		}
		cmd.Env = append(os.Environ(), "LANG_CPUPROFILE="+taken)
		failed := cmd.Run() != nil
		stderr.finish()
		if failed {
			os.Exit(1)
		}
		merge = append(merge, taken)
	}
	merged, err := exec.Command("go", merge...).Output()
	check(err)
	check(os.WriteFile(into, merged, 0o644))
}

// profileOf is the profile that guides a program's build, kept beside its source.
func profileOf(source string) string {
	path, err := filepath.Abs(strings.TrimSuffix(source, ".ts") + ".pgo")
	check(err)
	return path
}

// goCheck has Go compile the written program without linking it, which finds what a build
// would in an eighth of the time for a small program. The second stage already knows where the
// libraries' compiled forms are; without it, the program is built whole.
func goCheck(root, dir string, code []byte, opt options) {
	if !opt.refine {
		goBuild(root, dir, code, os.DevNull)
		return
	}
	files, err := refine.Prepare(root)()
	check(err)
	var imports strings.Builder
	for path, file := range files {
		if file == "" { // `unsafe` has no compiled form
			continue
		}
		fmt.Fprintf(&imports, "packagefile %s=%s\n", path, file)
	}
	source, config := filepath.Join(dir, "main.go"), filepath.Join(dir, "importcfg")
	check(os.WriteFile(source, code, 0o644))
	check(os.WriteFile(config, []byte(imports.String()), 0o644))
	// only whether Go takes it matters here, not how fast it would run: no optimizing, half the time
	build := exec.Command("go", "tool", "compile", "-N", "-l", "-importcfg", config, "-p", "main", "-o", os.DevNull, source)
	build.Dir, build.Stdout, build.Stderr = root, os.Stderr, os.Stderr
	if build.Run() != nil {
		notBuilt(dir)
	}
}

// notBuilt reports Go the compiler wrote and Go would not take, and stops.
func notBuilt(dir string) {
	os.RemoveAll(dir)
	fmt.Println("error: the program passed every check, but the Go written for it did not build.\n" +
		"This is a bug in the transpiler, not in your program; Go's report is above.")
	os.Exit(1)
}

// goBuild compiles the written Go into the program at out.
// OPT-T3: when no PGO profile or LANG_DEBUG is requested and cached `refine.Prepare(root)`
// archives are available, invoke `go tool compile` + `go tool link` directly (skipping
// `go build`'s package-graph discovery overhead), falling back seamlessly to `go build`.
func goBuild(root, dir string, code []byte, out string) {
	source := filepath.Join(dir, "main.go")
	check(os.WriteFile(source, code, 0o644))
	hasPGO := false
	if len(os.Args) > 2 && os.Args[1] != "profile" {
		if _, err := os.Stat(profileOf(os.Args[2])); err == nil {
			hasPGO = true
		}
	}
	if !hasPGO && os.Getenv("LANG_DEBUG") == "" {
		if tryDirectGoBuild(root, dir, source, out) {
			return
		}
	}
	// Hardened reproducible build flags (OPT-S4): strip host paths (-trimpath), skip VCS
	// stamping (-buildvcs=false), and drop DWARF/symtab (-s -w) unless LANG_DEBUG is set.
	arguments := []string{"build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w"}
	if os.Getenv("LANG_DEBUG") != "" {
		arguments = []string{"build", "-buildvcs=false"}
	}
	// a profile taken by `profile` tells Go what runs often: up to a sixth faster
	if hasPGO {
		arguments = append(arguments, "-pgo="+profileOf(os.Args[2]))
	}
	build := exec.Command("go", append(arguments, "-o", out, source)...)
	build.Dir, build.Stdout, build.Stderr = root, os.Stderr, os.Stderr
	env := os.Environ()
	if os.Getenv("GOGC") == "" {
		// the Go compiler is short-lived too: collecting less often takes a fourteenth off
		env = append(env, "GOGC=400")
	}
	build.Env = env
	if build.Run() != nil {
		notBuilt(dir)
	}
}

// tryDirectGoBuild compiles and links `source` directly via `go tool compile` and
// `go tool link` using cached `refine.Prepare(root)` export archives (`OPT-T3`).
// Returns false on any error so callers fall back transparently to `go build`.
func tryDirectGoBuild(root, dir, source, out string) bool {
	files, err := refine.Prepare(root)()
	if err != nil || len(files) == 0 {
		return false
	}
	var imports strings.Builder
	for path, file := range files {
		if file == "" {
			continue
		}
		fmt.Fprintf(&imports, "packagefile %s=%s\n", path, file)
	}
	config := filepath.Join(dir, "importcfg.build")
	obj := filepath.Join(dir, "main.a")
	defer os.Remove(config)
	defer os.Remove(obj)
	if os.WriteFile(config, []byte(imports.String()), 0o644) != nil {
		return false
	}
	env := os.Environ()
	if os.Getenv("GOGC") == "" {
		env = append(env, "GOGC=400")
	}
	compileCmd := exec.Command("go", "tool", "compile", "-trimpath", dir+"=>", "-importcfg", config, "-p", "main", "-complete", "-o", obj, source)
	compileCmd.Dir = root
	compileCmd.Env = env
	if compileCmd.Run() != nil {
		return false
	}
	linkCmd := exec.Command("go", "tool", "link", "-s", "-w", "-importcfg", config, "-buildmode=exe", "-o", out, obj)
	linkCmd.Dir = root
	linkCmd.Env = env
	return linkCmd.Run() == nil
}

// optimisations reads OPT: empty means all, "none" means none, or a list of names. "refine" is
// the second stage, without which every update of a list copies it.
func optimisations(s string) options {
	if s == "" {
		return options{stmt: true, fuse: true, loops: true, refine: true}
	}
	has := func(name string) bool { return strings.Contains(s, name) }
	return options{stmt: has("stmt"), fuse: has("fuse"), loops: has("loops"), refine: has("refine")}
}

// compile checks a program and, unless checkOnly, translates it.
func compile(root, file string, checkOnly bool, opt options) ([]byte, []string) {
	var libraries refine.Libraries
	if opt.refine && !checkOnly {
		libraries = refine.Prepare(root)
	}
	library = readNatives(root)
	done := phase("check")
	var whole *joined // the program in one file, where it has imports
	p, diagnostics, stop := load(root, file, func(p *program) { whole = joinEarly(root, p) })
	done()
	defer stop()
	defer func() {
		if whole != nil {
			whole.close()
		}
	}()
	// What the language does not have is said first: tsc, finding it, would talk of
	// something else.
	if p.tree.root != nil {
		if errors := append(forbidden(root, p), forbiddenImports(root, p)...); len(errors) > 0 {
			return nil, errors
		}
	}
	if errors := undecided(p, diagnostics); len(errors) > 0 {
		return nil, errors
	}
	if len(diagnostics) > 0 {
		return nil, explain(p, file, diagnostics)
	}
	back, bundled := func(s string) string { return s }, false
	if imports(p) {
		if whole == nil {
			whole = startJoined(root, p)
		}
		if errors := whole.refused(root, p); len(errors) > 0 {
			return nil, errors
		}
		whole.wait()
		restore, diagnostics := whole.restore, whole.diagnostics
		if errors := undecided(whole.whole, diagnostics); len(errors) > 0 {
			for i := range errors {
				errors[i] = restore(errors[i])
			}
			return nil, errors
		}
		if len(diagnostics) > 0 {
			return nil, append([]string{"error: joining the modules failed. This is a bug in the transpiler, not in your program:"}, explain(whole.whole, whole.whole.path, diagnostics)...)
		}
		p, back, bundled = whole.whole, restore, true
	}
	restored := func(messages []string) []string {
		for i := range messages {
			messages[i] = back(messages[i])
		}
		return messages
	}
	done = phase("rules")
	broken := rules(root, p, bundled)
	done()
	if len(broken) > 0 {
		return nil, restored(broken)
	}
	done = phase("emit")
	source, errors := emit(p, opt)
	done()
	if len(errors) > 0 {
		return nil, restored(errors)
	}
	if opt.report {
		var found []string
		for _, note := range advise(p) {
			found = append(found, "could be better: "+note)
		}
		for _, note := range notes {
			found = append(found, "optimised: "+strings.ReplaceAll(note, "1 steps", "1 step"))
		}
		for _, line := range restored(found) {
			fmt.Fprintln(os.Stderr, line)
		}
	}
	// Formatting means parsing and printing it all; only `build` shows the text to anyone.
	written := []byte(source)
	malformed := func() []string {
		if _, err := format.Source([]byte(source)); err != nil {
			return []string{"error: the Go written for this program is malformed. This is a bug in the transpiler, not in your program: " + err.Error(), source}
		}
		return nil
	}
	var stage2Counts map[string]int
	if libraries != nil { // also for `check`, so that what is accepted there gets through both stages
		done = phase("refine")
		refined, counts, err := refine.Source(libraries, written)
		done()
		if err != nil {
			if wrong := malformed(); wrong != nil {
				return nil, wrong
			}
			if limit := goCannot(err.Error()); limit != "" {
				return nil, []string{"error: " + limit}
			}
			return nil, []string{"error: the second stage could not read the Go written for this program. This is a bug in the transpiler, not in your program: " + err.Error()}
		}
		if opt.report && counts["in-place"] > 0 {
			fmt.Fprintf(os.Stderr, "optimised: %d list updates are done in place\n", counts["in-place"])
		}
		stage2Counts = counts
		written = refined
	} else if wrong := malformed(); wrong != nil {
		return nil, wrong
	}
	if checkOnly {
		return nil, nil
	}
	final := document(annotate(written, p.facts, positions(p, back)), stage2Counts, p.ensureIndex())
	// Stage-3 unconditional AST security gate (C1-C5, OPT-S5): verifies imports, bans all
	// //go:* directives and user func init(), and confirms final Go parses cleanly even under OPT=none.
	if err := verifyGeneratedGo(final); err != nil {
		return nil, []string{"error: " + err.Error()}
	}
	return final, nil
}

// goCannot says, in the program's own terms, that it asks for a shape Go has no way to hold.
func goCannot(report string) string {
	if strings.Contains(report, "instantiation cycle") {
		return "a generic function calls itself at a larger type (as `f<List<T>>` inside `f<T>`), which cannot be compiled; keep the type the same"
	}
	return ""
}
