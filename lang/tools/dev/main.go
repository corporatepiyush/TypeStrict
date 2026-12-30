// Command dev is the project's tools: the checks, the test runners and the program generators.
//
// Usage, from lang/:
//
//	go run ./tools/dev <command> [arguments]
//
// The gate, and its parts:
//
//	go run ./tools/dev verify [--fast] [--all] [--network]
//	    the gate before a commit. --fast leaves the corpus out; --all runs what has not changed
//	    too; --network also runs the programs that open a local port
//	go run ./tools/dev accept [--all]            what must be accepted or refused, and plain tsc
//	go run ./tools/dev guide [--all]             the programs of docs/guide.md
//	go run ./tools/dev run [--matrix] [--all] [--network] [--update] [--race] [--opt o,o] [names...]
//	    the examples at each level. --matrix runs the corpus instead; --update writes expected
//	    output from what is printed; --race builds with the race detector; --opt picks among
//	    none, all, refined; names keeps the programs whose name contains one
//
// Looking for defects (OUT and DIR are scratch folders):
//
//	go run ./tools/dev combine OUT [chains]      values through chains of features (default 6)
//	go run ./tools/dev break OUT [mutants]       silly and mangled source (default 4000)
//	go run ./tools/dev contradict OUT            programs that break a constraint
//	go run ./tools/dev cases OUT [rounds]        kinds and monads in combination (default 3)
//	go run ./tools/dev fuzz [programs] [seed]    in-place updates against plain ones (40, 1)
//	go run ./tools/dev triage DIR                compile and run a folder, group the failures
//
// Speed:
//
//	go run ./tools/dev bench [--record] [names...]     workloads against their JavaScript twins
//	go run ./tools/dev csv [--out PATH] [--baselines PATH] [--refresh-baselines] [--history PATH] [--record-history] [--label VER] [--runs N] [--suites S] [names...]  Node, Bun, Go (1x cached) vs TypeStrict CSV
//	go run ./tools/dev inspect [names...]              what Go made of those bench built
//	go run ./tools/dev measure [--pgo] [--opt o] [names...]   the micro-benchmarks
//	go run ./tools/dev pgo                             with and without a profile
//	go run ./tools/dev endtoend [names...]             every program, part by part
//	go run ./tools/dev profile [--summary] [names...]  profiles and their summary
//
// Applications and cleaning:
//
//	go run ./tools/dev apps [docstore] [notes]   build and drive the applications (both)
//	go run ./tools/dev clean                     remove everything built (.build)
//
// Exit status: 0 done, 1 something failed, 2 wrong usage.
//
// Environment:
//
//	JOBS=n            programs compiled at once (default by processors and memory; jobs.go)
//	RUNS=n            times bench runs each workload (default 7)
//	PROFILE=dir|file  bench: a folder for CPU profiles; apps: a CPU profile of the server
//	DETAIL=1          inspect: list each escape and refused inlining
//	BENCH=1           apps: add a load test
//	PGBIN             folder of the PostgreSQL programs, for apps notes
//	WEB_PORT, DB_PORT ports apps notes uses (18080, 54329)
//	TSC               the TypeScript checker to use instead of node_modules'
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
)

// commands are the subcommands, by name.
var commands = map[string]func(root string, args []string) error{
	"verify": verify, "accept": accept, "guide": guide, "run": runExamples,
	"combine": combine, "break": breakIt, "contradict": contradict, "triage": triage, "cases": monadCases,
	"bench": jetstream, "csv": csvBench, "inspect": inspect, "measure": measure, "pgo": pgo,
	"endtoend": endToEnd, "profile": profileAll, "fuzz": fuzz, "apps": apps, "clean": clean,
}

// main finds the language's folder and runs the named command in it.
func main() {
	if os.Getenv("GOGC") == "" {
		debug.SetGCPercent(400)
	}
	if len(os.Args) < 2 || commands[os.Args[1]] == nil {
		fmt.Fprintln(os.Stderr, "usage: go run ./tools/dev verify|accept|guide|run|combine|break|contradict|triage|bench|csv|inspect|measure|pgo|endtoend|profile|fuzz|apps|clean ...")
		os.Exit(2)
	}
	root, err := languageRoot()
	if err == nil {
		err = commands[os.Args[1]](root, os.Args[2:])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// clean removes every build the tools and `langc run` have left. Do not run it beside another run.
func clean(root string, _ []string) error {
	return os.RemoveAll(filepath.Join(root, ".build"))
}

// languageRoot is the folder holding the language's go.mod, at or above the current one.
func languageRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		for _, at := range []string{dir, filepath.Join(dir, "lang")} {
			if data, err := os.ReadFile(filepath.Join(at, "go.mod")); err == nil && strings.HasPrefix(string(data), "module lang\n") {
				return at, nil
			}
		}
		up := filepath.Dir(dir)
		if up == dir {
			return "", fmt.Errorf("run this from inside the project")
		}
		dir = up
	}
}

// each calls f for every index below n, a few at a time; each call writes only its own slot.
func each(n int, f func(i int)) {
	var wg sync.WaitGroup
	slots := make(chan struct{}, workers)
	for i := range n {
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			f(i)
		})
	}
	wg.Wait()
}

// command runs a program in a folder and gives back all it printed.
func command(dir string, env []string, name string, args ...string) (string, error) {
	c := exec.Command(name, args...)
	c.Dir = dir
	c.Env = append(os.Environ(), env...)
	out, err := c.CombinedOutput()
	return string(out), err
}

var (
	compilerMu    sync.Mutex
	compilerBuilt = map[string]string{}
)

// compiler builds the compiler once per process and gives its path, avoiding redundant
// `go build ./compiler` invocations during multi-stage commands like `dev verify`.
func compiler(root string) (string, error) {
	compilerMu.Lock()
	if path, ok := compilerBuilt[root]; ok {
		compilerMu.Unlock()
		return path, nil
	}
	compilerMu.Unlock()

	path := filepath.Join(root, ".build", "langc")
	if out, err := command(root, nil, "go", "build", "-o", path, "./compiler"); err != nil {
		return "", fmt.Errorf("the compiler does not build:\n%s", out)
	}
	compilerMu.Lock()
	compilerBuilt[root] = path
	compilerMu.Unlock()
	return path, nil
}

// head is the first n lines of a text.
func head(text string, n int) string {
	lines := strings.SplitN(text, "\n", n+1)
	return strings.Join(lines[:min(n, len(lines))], "\n")
}

// cut shortens a text to n bytes.
func cut(text string, n int) string { return text[:min(n, len(text))] }
