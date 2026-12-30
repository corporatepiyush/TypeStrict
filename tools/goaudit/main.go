// goaudit reads Go programs as typed syntax trees and reports what could be faster or go wrong.
// Nothing is changed: it only reports. Packages are built (not run) to ask the compiler what
// only it knows.
//
// Usage, from tools/goaudit:
//
//	go run . [flags] file.go... | package...
//
// Each file is a program of its own; a package is named as `go list` takes it. Imports are
// resolved in the module at -root.
//
//	go run . -root ~/code/service ./...                every package of another module
//	go run . prog.go other.go                          two single-file programs
//	go run . -root "$(go env GOROOT)/src" strings      the standard library
//
// Flags:
//
//	-root dir        module in which imports are resolved (default ".")
//	-list            print every check, its group and what it reports
//	-check id        report only this check:           go run . -check string-grow .
//	-proven          only the checks that have passed on real code
//	-compiler=false  read source only; by default each target is built with
//	                 -gcflags=-m=2 and the bounds report, and a finding the compiler
//	                 disproves is dropped, one it confirms says why as [Go: ...]
//	-sample n        print n findings drawn at random, each with its code, to judge how
//	                 often a check is right:           go run . -sample 40 -root ~/code/service ./...
//	-seed n          which findings -sample draws (default 1)
//	-slabs           list the small allocations that a loop or a block could make as one
//	-graph           print structural call-graph, complexity, interface, and risk metrics
//	-graph-out dir   export the full partitioned multi-JSON codebase graph into dir
//	-json            emit findings (or -graph report) as structured JSON
//	-profile file    an allocation profile of a run, to order -slabs by how often each
//	                 happens:                          go run . -slabs -profile mem.out ./rt
//	                 A profile at the default rate is a sample: one of its counts alone can
//	                 be far off. For exact ones: go test -memprofile m -memprofilerate=1
//	-j n             goroutines to share the checks among, at most 8
//	-stats           print how long each stage took, on standard error
//	-fixes dir       score the checks against the before and after cases in dir
//	-look ids        run these comma separated checks on the directories given, read leniently
//
// Exit status: 0 nothing found, 1 findings, 2 something could not be audited (an unknown check,
// a target that is missing or does not compile).
//
// Environment: GOGC (default here 75).
//
// Every program is parsed, type-checked and analysed once. The goroutines that run the checks
// then only read, each its own fixed share of the declarations, and findings are printed in
// the order of the source.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/printer"
	"go/token"
	"go/types"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// finding is one place where one check fired.
type finding struct {
	check       *check
	file        string
	line        int
	code        string
	why         string // what the Go compiler said of it, if it was asked and had something
	fn          string // enclosing function/method name, if any
	fanIn       int    // static call-graph fan-in of enclosing function
	handlerHops int    // call hops from nearest HTTP handler (-1 if unreachable)
}

// jsonFinding is the structured JSON output shape emitted when -json is set.
type jsonFinding struct {
	File        string `json:"file"`
	Line        int    `json:"line"`
	Check       string `json:"check"`
	Group       string `json:"group"`
	Message     string `json:"message"`
	Code        string `json:"code"`
	CompilerWhy string `json:"compiler_why,omitempty"`
	Function    string `json:"function,omitempty"`
	FanIn       int    `json:"fan_in,omitempty"`
	HandlerHops int    `json:"handler_hops"`
}

// source is one program or package to be read.
type source struct {
	name    string
	path    string // its import path, "main" for a program
	files   []string
	imports map[string]string // source import path to the one to load, where they differ
}

// describe turns the arguments into sources and finds the export data of all they import.
func describe(root string, args []string) (sources []source, exports map[string]string, err error) {
	var patterns []string
	for _, a := range args {
		if !strings.HasSuffix(a, ".go") {
			patterns = append(patterns, a)
			continue
		}
		abs, err := filepath.Abs(a)
		if err != nil {
			return nil, nil, err
		}
		sources = append(sources, source{name: filepath.Base(filepath.Dir(abs)), path: "main", files: []string{abs}})
	}
	// the imports of the single files, read from their headers
	wanted := map[string]bool{}
	for _, s := range sources {
		file, err := parser.ParseFile(token.NewFileSet(), s.files[0], nil, parser.ImportsOnly)
		if err != nil {
			return nil, nil, err
		}
		for _, i := range file.Imports {
			name, _ := strconv.Unquote(i.Path.Value)
			wanted[name] = true
		}
	}
	for name := range wanted {
		patterns = append(patterns, name)
	}
	exports = map[string]string{}
	if len(patterns) == 0 {
		return sources, exports, nil
	}
	cmd := exec.Command("go", append([]string{"list", "-e", "-export", "-deps", "-json=ImportPath,Dir,GoFiles,Export,DepOnly,ImportMap,Error"}, patterns...)...)
	cmd.Dir, cmd.Stderr = root, os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, nil, fmt.Errorf("go list: %w", err)
	}
	for decoder := json.NewDecoder(bytes.NewReader(out)); decoder.More(); {
		var p struct {
			ImportPath, Dir, Export string
			GoFiles                 []string
			DepOnly                 bool
			ImportMap               map[string]string
			Error                   *struct{ Err string }
		}
		if err := decoder.Decode(&p); err != nil {
			return nil, nil, err
		}
		if p.Export != "" {
			exports[p.ImportPath] = p.Export
		}
		if p.DepOnly || wanted[p.ImportPath] && !slices.Contains(args, p.ImportPath) {
			continue
		}
		if p.Error != nil && len(p.GoFiles) == 0 {
			return nil, nil, fmt.Errorf("%s: %s", p.ImportPath, p.Error.Err)
		}
		s := source{name: p.ImportPath, path: p.ImportPath, imports: p.ImportMap}
		for _, f := range p.GoFiles {
			s.files = append(s.files, filepath.Join(p.Dir, f))
		}
		if len(s.files) > 0 {
			sources = append(sources, s)
		}
	}
	return sources, exports, nil
}

// mapped imports through a package's own renaming, as vendored imports need.
type mapped struct {
	from    types.Importer
	renamed map[string]string
}

func (m mapped) Import(path string) (*types.Package, error) {
	if to, ok := m.renamed[path]; ok {
		path = to
	}
	return m.from.Import(path)
}

// load parses and type-checks the sources and makes each one's passes, so that all there is
// to know is known before any check runs. A source that does not check is left out, with the
// reason on standard error, and counted.
func load(root string, args []string, ask bool) (units []*unit, names []string, left int, err error) {
	return loadMode(root, args, ask, false)
}

// loadMode shares parsing and type-checking between full audits and graph-only runs.
// When graphOnly is true, unused CFG/liveness/data/slab passes are skipped, cutting
// -graph / -graph-out CPU time and heap allocations dramatically.
func loadMode(root string, args []string, ask, graphOnly bool) (units []*unit, names []string, left int, err error) {
	sources, exports, err := describe(root, args)
	if err != nil {
		return nil, nil, 0, err
	}
	fset := token.NewFileSet()
	base := importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) { return os.Open(exports[path]) })
	// parsing takes no part in another file: all at once, a few goroutines sharing them
	parsed, broken := make([][]*ast.File, len(sources)), make([]error, len(sources))
	var running sync.WaitGroup
	slots := make(chan struct{}, runtime.GOMAXPROCS(0))
	for i, s := range sources {
		slots <- struct{}{}
		running.Go(func() {
			defer func() { <-slots }()
			for _, path := range s.files {
				file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution|parser.ParseComments)
				if err != nil {
					broken[i] = err
					return
				}
				parsed[i] = append(parsed[i], file)
			}
		})
	}
	running.Wait()
	// the importer is shared and type checking goes in order; what follows it reads one program
	// alone, and runs beside the checking of the next
	analysed := make([]*unit, len(sources)) // the nth is written by the nth analysis alone
	for i, s := range sources {
		files := parsed[i]
		if broken[i] != nil {
			fmt.Fprintf(os.Stderr, "goaudit: %s left out: %v\n", s.name, broken[i])
			left++
			continue
		}
		info := &types.Info{
			Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
			Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Implicits: map[ast.Node]types.Object{},
		}
		conf := types.Config{Importer: mapped{base, s.imports}}
		pkg, err := conf.Check(s.path, fset, files, info)
		if err != nil {
			fmt.Fprintf(os.Stderr, "goaudit: %s left out: %v\n", s.name, err)
			left++
			continue
		}
		slots <- struct{}{}
		running.Go(func() {
			defer func() { <-slots }()
			u := newUnit(fset, files, info, pkg)
			if graphOnly {
				u.prepareGraphOnly()
				analysed[i] = u
				return
			}
			if ask { // a build of its own, so it runs beside the others
				targets := s.files
				if s.path != "main" {
					targets = []string{s.path}
				}
				u.facts = compilerFacts(root, targets)
			}
			u.prepare()
			analysed[i] = u
		})
	}
	running.Wait()
	for i, u := range analysed {
		if u != nil {
			units, names = append(units, u), append(names, sources[i].name)
		}
	}
	return units, names, left, nil
}

// proven are the checks that match two or more real fixes' worth of code and whose sampled
// findings on unmined code were at least half real (docs/audit-scoreboard.md).
var proven = map[string]bool{"sender-left-blocked": true, "lock-not-released": true, "body-not-closed": true, "file-not-closed": true, "string-grow": true, "error-not-wrapped": true}

// task is one declaration to ask every check about.
type task struct {
	u    *unit
	name string
	decl ast.Decl
}

// inspect asks every check about every node of one declaration.
func inspect(t task, x *index, found func(finding)) {
	type at struct {
		c    *check
		line int
	}
	seen := map[at]bool{}
	ast.Inspect(t.decl, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		report := func(c *check) {
			key := at{c, t.u.fset.PositionFor(n.Pos(), false).Line}
			note, wrong := t.u.answered(c.id, n)
			if seen[key] || wrong {
				return
			}
			seen[key] = true
			var code firstLine
			// the error it stops with is the point: nothing past the first line is wanted
			_ = printer.Fprint(&code, t.u.fset, n)
			fnName, fanIn, hHops := "", 0, -1
			if enc := t.u.function(n); enc != nil {
				fnName = t.u.bodyName(enc)
				if t.u.cg != nil {
					fanIn = t.u.cg.fanIn[enc]
					if d, ok := t.u.cg.handlerDist[enc]; ok {
						hHops = d
					}
				}
			}
			found(finding{c, t.name, key.line, string(code.text), note, fnName, fanIn, hHops})
		}
		for _, list := range [2][]*check{x.kinds[reflect.TypeOf(n)], x.any} {
			for _, c := range list {
				if c.fires(t.u, n) {
					report(c)
				}
			}
		}
		if marked := t.u.marked[n]; len(marked) > 0 {
			for _, id := range slices.Sorted(maps.Keys(marked)) {
				if c := x.marks[id]; c != nil {
					report(c)
				}
			}
		}
		return true
	})
}

// firstLine takes what is written up to the first line end and refuses the rest.
type firstLine struct{ text []byte }

func (f *firstLine) Write(p []byte) (int, error) {
	if i := bytes.IndexByte(p, '\n'); i >= 0 {
		f.text = append(f.text, p[:i]...)
		return i, io.ErrShortWrite
	}
	f.text = append(f.text, p...)
	return len(p), nil
}

// maxWorkers is the most goroutines the checks are shared among.
const maxWorkers = 8

// audit starts the goroutines and waits for them: the nth takes every declaration whose
// number leaves n over when divided by their count. Each finding is one write to out. It
// returns how often each check fired.
func audit(units []*unit, names []string, workers int, only string, out io.Writer) map[string]int {
	var tasks []task
	for i, u := range units {
		for _, file := range u.files {
			name := names[i]
			if len(u.files) > 1 {
				name += "/" + filepath.Base(u.fset.PositionFor(file.Pos(), false).Filename)
			}
			for _, d := range file.Decls {
				tasks = append(tasks, task{u, name, d})
			}
		}
	}
	x := indexed()
	var running sync.WaitGroup
	counted := make([]map[string]int, workers) // the nth is written by the nth goroutine alone
	said := make([]bytes.Buffer, len(tasks))   // written out in the order of the source, not of arrival
	for worker := range workers {
		running.Go(func() {
			own := map[string]int{}
			counted[worker] = own
			for i := worker; i < len(tasks); i += workers {
				inspect(tasks[i], x, func(f finding) {
					if only == "" || f.check.id == only {
						own[f.check.id]++
						if f.why != "" {
							f.why = "  [Go: " + f.why + "]"
						}
						fmt.Fprintf(&said[i], "%s:%d: [%s] %s: %.110s%s\n", f.file, f.line, f.check.id, f.check.says, f.code, f.why)
					}
				})
			}
		})
	}
	running.Wait()
	for i := range said {
		// a reader that has gone away is not the auditor's failure
		_, _ = out.Write(said[i].Bytes())
	}
	total := map[string]int{}
	for _, own := range counted {
		for id, n := range own {
			total[id] += n
		}
	}
	return total
}

// auditJSON runs all checks and writes findings as a structured JSON report.
func auditJSON(units []*unit, names []string, workers int, only string, out io.Writer) map[string]int {
	var tasks []task
	for i, u := range units {
		for _, file := range u.files {
			name := names[i]
			if len(u.files) > 1 {
				name += "/" + filepath.Base(u.fset.PositionFor(file.Pos(), false).Filename)
			}
			for _, d := range file.Decls {
				tasks = append(tasks, task{u, name, d})
			}
		}
	}
	x := indexed()
	var running sync.WaitGroup
	perTask := make([][]jsonFinding, len(tasks))
	counted := make([]map[string]int, workers)
	for worker := range workers {
		running.Go(func() {
			own := map[string]int{}
			counted[worker] = own
			for i := worker; i < len(tasks); i += workers {
				inspect(tasks[i], x, func(f finding) {
					if only == "" || f.check.id == only {
						own[f.check.id]++
						perTask[i] = append(perTask[i], jsonFinding{
							File:        f.file,
							Line:        f.line,
							Check:       f.check.id,
							Group:       f.check.group,
							Message:     f.check.says,
							Code:        f.code,
							CompilerWhy: f.why,
							Function:    f.fn,
							FanIn:       f.fanIn,
							HandlerHops: f.handlerHops,
						})
					}
				})
			}
		})
	}
	running.Wait()
	all := []jsonFinding{}
	for _, list := range perTask {
		all = append(all, list...)
	}
	total := map[string]int{}
	for _, own := range counted {
		for id, n := range own {
			total[id] += n
		}
	}
	payload := struct {
		Total    int            `json:"total"`
		Counts   map[string]int `json:"counts"`
		Findings []jsonFinding  `json:"findings"`
	}{Total: len(all), Counts: total, Findings: all}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	_ = enc.Encode(payload)
	return total
}

func main() {
	root := flag.String("root", ".", "module in which imports are resolved")
	only := flag.String("check", "", "report only this check")
	workers := flag.Int("j", min(runtime.GOMAXPROCS(0), maxWorkers), "goroutines to share the checks among, at most 8")
	only5 := flag.Bool("proven", false, "run only the checks that have passed on real code")
	ask := flag.Bool("compiler", true, "build each target and take what the Go compiler says of escapes, bounds and inlining")
	stats := flag.Bool("stats", false, "print how long each stage took, on standard error")
	fixes := flag.String("fixes", "", "score the checks against the before and after cases in this directory")
	other := flag.String("look", "", "comma separated checks to run on the directories given, read leniently")
	pool := flag.Bool("slabs", false, "list the small allocations that a loop or a block could make as one")
	profile := flag.String("profile", "", "an allocation profile of a run, to order -slabs by how often each happens")
	graphMode := flag.Bool("graph", false, "print structural call-graph, complexity, interface, and risk metrics")
	graphOut := flag.String("graph-out", "", "export the full partitioned multi-JSON codebase graph into this directory")
	asJSON := flag.Bool("json", false, "emit findings (or -graph report) as structured JSON")
	list := flag.Bool("list", false, "print every check, its group and what it reports")
	sample := flag.Int("sample", 0, "print this many findings drawn at random, each with its code, to judge how often a check is right")
	seed := flag.Uint64("seed", 1, "which findings -sample draws")
	flag.Parse()
	if *only5 {
		checks = slices.DeleteFunc(checks, func(c *check) bool { return !proven[c.id] })
	}
	if *list {
		for _, c := range checks {
			fmt.Printf("%-9s %-34s %s\n", c.group, c.id, c.says)
		}
		return
	}
	if *other != "" {
		for _, id := range strings.Split(*other, ",") {
			if !slices.ContainsFunc(checks, func(c *check) bool { return c.id == id }) {
				fail(fmt.Errorf("no check named %q", id))
			}
		}
		if err := look(flag.Args(), strings.Split(*other, ","), min(max(1, *workers), maxWorkers), os.Stdout); err != nil {
			fail(err)
		}
		return
	}
	if *fixes != "" {
		if err := score(*fixes, min(max(1, *workers), maxWorkers), os.Stdout); err != nil {
			fail(err)
		}
		return
	}
	if flag.NArg() == 0 {
		fail(fmt.Errorf("usage: goaudit [-root dir] [-check id] [-j n] file.go... | package..."))
	}
	// packages are analysed side by side, so more is in the making at once: collecting sooner
	// holds the peak near what one at a time took, at no cost in time
	if os.Getenv("GOGC") == "" {
		debug.SetGCPercent(75)
	}
	if *only != "" && !slices.ContainsFunc(checks, func(c *check) bool { return c.id == *only }) {
		fail(fmt.Errorf("no check named %q among those run", *only))
	}
	start := time.Now()
	isGraph := *graphMode || *graphOut != ""
	units, names, left, err := loadMode(*root, flag.Args(), *ask && !isGraph, isGraph)
	if err != nil {
		fail(err)
	}
	if len(units) == 0 {
		fail(fmt.Errorf("nothing was audited"))
	}
	// what follows covers what could be read; the status says if that is not the whole answer
	status := 0
	if left > 0 {
		status = 2
	}
	defer func() { os.Exit(status) }()
	loaded := time.Now()
	*workers = min(max(1, *workers), maxWorkers)
	var counts map[string]int
	if isGraph {
		rep, ws := buildGraphReportFull(units, names)
		if *graphOut != "" {
			if err := writePartitionedGraph(*graphOut, rep, ws); err != nil {
				fail(err)
			}
			if *stats {
				fmt.Fprintf(os.Stderr, "goaudit: wrote partitioned codegraph (%d pkgs, %d funcs, %d edges) to %s in %v\n",
					len(rep.Packages), len(ws.nodes), len(ws.edges), *graphOut, time.Since(start).Round(time.Millisecond))
			}
		}
		if *graphMode || *graphOut == "" {
			if err := writeGraphReport(rep, *asJSON, os.Stdout); err != nil {
				fail(err)
			}
		}
		if *stats && *graphOut == "" {
			fmt.Fprintf(os.Stderr, "goaudit: graph (%d pkgs, %d funcs, %d edges): loaded in %v, built in %v\n",
				len(rep.Packages), len(ws.nodes), len(ws.edges), loaded.Sub(start).Round(time.Millisecond), time.Since(loaded).Round(time.Millisecond))
		}
		return
	}
	if *pool {
		if !*ask {
			fail(fmt.Errorf("-slabs needs the compiler: what is allocated is what it says is"))
		}
		often, err := allocated(*profile)
		if err != nil {
			fail(err)
		}
		slabs(units, often, os.Stdout)
		if *stats {
			fmt.Fprintf(os.Stderr, "goaudit: slabs on %d programs: loaded in %v, analysed in %v\n",
				len(units), loaded.Sub(start).Round(time.Millisecond), time.Since(loaded).Round(time.Millisecond))
		}
		return
	}
	if *asJSON {
		counts = auditJSON(units, names, *workers, *only, os.Stdout)
	} else if *sample > 0 {
		counts = drawn(units, names, *workers, *only, *sample, *seed, os.Stdout)
	} else {
		counts = audit(units, names, *workers, *only, os.Stdout)
		// the totals, in the order the checks were written
		fmt.Println()
		for _, c := range checks {
			if n := counts[c.id]; n > 0 {
				fmt.Printf("%6d  %-6s %-30s %s\n", n, c.group, c.id, c.says)
			}
		}
	}
	if *stats {
		fmt.Fprintf(os.Stderr, "goaudit: %d checks on %d programs: loaded in %v, checked in %v by %d goroutines\n",
			len(checks), len(units), loaded.Sub(start).Round(time.Millisecond), time.Since(loaded).Round(time.Millisecond), *workers)
	}
	if status == 0 && len(counts) > 0 {
		status = 1
	}
}

// fail ends with status 2, for what could not be audited; 1 is for what was found.
func fail(err error) {
	fmt.Fprintln(os.Stderr, "goaudit:", err)
	os.Exit(2)
}
