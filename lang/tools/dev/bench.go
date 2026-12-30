// The benchmarks: each workload against its JavaScript twin, what Go made of it, what Go's
// runtime saw, the whole path from source to run, and profile-guided builds.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// ran is one finished run of a program.
type ran struct {
	stdout, stderr string
	took           time.Duration
	code           int
	timedOut       bool
	peak           int64 // the largest resident set, in bytes on macOS
}

// execute runs a program in a folder with more variables set, and stops it at the limit.
func execute(dir string, env []string, limit time.Duration, stdin, name string, args ...string) ran {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	c := exec.CommandContext(ctx, name, args...)
	c.Dir, c.Env, c.Stdin = dir, append(os.Environ(), env...), strings.NewReader(stdin)
	var out, errs bytes.Buffer
	c.Stdout, c.Stderr = &out, &errs
	start := time.Now()
	err := c.Run()
	r := ran{stdout: out.String(), stderr: errs.String(), took: time.Since(start), timedOut: ctx.Err() != nil}
	if c.ProcessState != nil {
		r.code = c.ProcessState.ExitCode()
		if usage, ok := c.ProcessState.SysUsage().(*syscall.Rusage); ok {
			r.peak = usage.Maxrss
			if runtime.GOOS == "linux" { // told in kilobytes there
				r.peak *= 1024
			}
		}
	} else if err != nil {
		r.code, r.stderr = -1, err.Error()
	}
	return r
}

// built compiles a program with the compiler and then with Go, into a folder; it gives the Go.
func built(root, langc, src, dir string, env []string, goflags ...string) (code, notes string, err error) {
	code, notes, err = emitted(root, langc, src, dir, env)
	if err != nil {
		return "", "", err
	}
	args := append(append([]string{"build"}, goflags...), "-o", filepath.Join(dir, "program"), filepath.Join(dir, "main.go"))
	if said, err := command(root, nil, "go", args...); err != nil {
		return "", "", fmt.Errorf("Go does not build: %s", cut(said, 2000))
	}
	return code, notes, nil
}

// emitted compiles a program into a folder, as far as the Go.
func emitted(root, langc, src, dir string, env []string) (code, notes string, err error) {
	c := exec.Command(langc, "build", src)
	c.Env = append(append(os.Environ(), "LANG_ROOT="+root), env...)
	var out, errs bytes.Buffer
	c.Stdout, c.Stderr = &out, &errs
	if err := c.Run(); err != nil {
		return "", "", fmt.Errorf("does not compile: %s", cut(out.String()+errs.String(), 800))
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), out.Bytes(), 0o644); err != nil {
		return "", "", err
	}
	return out.String(), errs.String(), nil
}

// workloads are the programs of bench: each name once, by its source.
func workloads(root string, folders ...string) (map[string]string, []string) {
	out := map[string]string{}
	var names []string
	for _, folder := range folders {
		found, _ := filepath.Glob(filepath.Join(root, "bench", folder, "*.ts"))
		for _, src := range found {
			name := strings.TrimSuffix(filepath.Base(src), ".ts")
			out[name], names = src, append(names, name)
		}
	}
	return out, names
}

// jetstream times each workload against its JavaScript twin, best of seven (RUNS).
func jetstream(root string, args []string) error {
	record := slices.Contains(args, "--record")
	sources, names := workloads(root, "jetstream", "jetstream3", "structures", "apps", "extended")
	if wanted := slices.DeleteFunc(slices.Clone(args), func(a string) bool { return a == "--record" }); len(wanted) > 0 {
		names = wanted
	}
	langc, err := compiler(root)
	if err != nil {
		return err
	}
	runs := 7
	if n, err := strconv.Atoi(os.Getenv("RUNS")); err == nil {
		runs = n
	}
	out := filepath.Join(root, ".build", "jetstream")
	best := func(env []string, name string, args ...string) (time.Duration, string, string) {
		runDir, err := os.MkdirTemp("", "tsbench-")
		if err != nil {
			return 0, "", err.Error()
		}
		defer os.RemoveAll(runDir)
		var least time.Duration
		var last string
		for range runs {
			r := execute(runDir, env, 600*time.Second, "", name, args...)
			if r.code != 0 || r.timedOut {
				return 0, "", cut(strings.TrimSpace(r.stderr), 300)
			}
			if least == 0 || r.took < least {
				least = r.took
			}
			last = strings.TrimSpace(r.stdout)
		}
		return least, last, ""
	}
	failed := 0
	fmt.Printf("%-14s %9s %9s  ratio\n", "workload", "ours ms", "node ms")
	for _, name := range names {
		dir := filepath.Join(out, name)
		if _, _, err := built(root, langc, sources[name], dir, nil); err != nil {
			fmt.Printf("%-14s %v\n", name, err)
			failed++
			continue
		}
		var profile []string
		if into := os.Getenv("PROFILE"); into != "" {
			profile = []string{"LANG_CPUPROFILE=" + filepath.Join(into, name+".cpu")}
		}
		ours, mine, problem := best(profile, filepath.Join(dir, "program"))
		var theirs time.Duration
		var want string
		js := strings.TrimSuffix(sources[name], ".ts") + ".js"
		if _, err := os.Stat(js); err == nil {
			theirs, want, _ = best(nil, "node", js)
		}
		golden := strings.TrimSuffix(sources[name], ".ts") + ".out"
		if record && theirs > 0 {
			if err := os.WriteFile(golden, []byte(want+"\n"), 0o644); err != nil {
				return err
			}
		}
		if data, err := os.ReadFile(golden); err == nil {
			want = strings.TrimSpace(string(data))
		}
		note := ""
		switch {
		case problem != "":
			note = "FAILED " + problem
			failed++
		case want != "" && mine != want:
			note = fmt.Sprintf("DIFFERS: %q vs %q", cut(mine, 80), cut(want, 80))
			failed++
		}
		ms := func(t time.Duration) string {
			if t == 0 {
				return "        -"
			}
			return fmt.Sprintf("%9.0f", float64(t.Microseconds())/1000)
		}
		ratio := "     -"
		if ours > 0 && theirs > 0 {
			ratio = fmt.Sprintf("%6.2f", float64(ours)/float64(theirs))
		}
		fmt.Printf("%-14s %s %s %s  %s\n", name, ms(ours), ms(theirs), ratio, note)
	}
	if failed > 0 {
		return fmt.Errorf("%d failed", failed)
	}
	return nil
}

// statsIn reads the `name=number` pairs the runtime prints when LANG_STATS is set.
var statsIn = regexp.MustCompile(`(\w+)=(\d+)`)

// stats reads the runtime's line of counts from what a program wrote to standard error.
func stats(stderr string) map[string]int64 {
	out := map[string]int64{}
	for line := range strings.SplitSeq(stderr, "\n") {
		if strings.HasPrefix(line, "stats ") {
			for _, m := range statsIn.FindAllStringSubmatch(line, -1) {
				out[m[1]], _ = strconv.ParseInt(m[2], 10, 64)
			}
		}
	}
	return out
}

// gcReportLine parses one diagnostic line from `go build -gcflags="-m=2 -L -d=ssa/check_bce/debug=1"`.
// Under `-L`, a location remapped by `//line` carries the real `.go` file in brackets:
//
//	@/15/foo.ts:12:5[/abs/path/main.go:88:12]: x escapes to heap
//
// Without `//line`, it is simply `path/main.go:88:12: message`.
var gcReportLine = regexp.MustCompile(`^(?:[^\[\]]*\[)?([^\[\]]*\.go):(\d+):(\d+)\]?: (.*)$`)

// told keeps the lines of Go's report that are about the program's own file,
// normalizing `-L` bracketed `//line` prefixes to `rel:line:col: message`.
func told(root, main, report string) []string {
	rel, err := filepath.Rel(root, main)
	if err != nil {
		rel = main
	}
	rel = filepath.Clean(rel)
	absMain := filepath.Clean(main)
	if a, err := filepath.Abs(absMain); err == nil {
		absMain = a
	}
	var out []string
	for l := range strings.SplitSeq(report, "\n") {
		m := gcReportLine.FindStringSubmatch(strings.TrimSpace(l))
		if m == nil {
			continue
		}
		file := filepath.Clean(m[1])
		matched := file == rel || file == absMain || m[1] == "./"+rel || m[1] == main
		if !matched && !filepath.IsAbs(file) {
			matched = filepath.Clean(filepath.Join(root, file)) == absMain
		}
		if matched {
			out = append(out, fmt.Sprintf("%s:%s:%s: %s", rel, m[2], m[3], m[4]))
		}
	}
	return out
}

// escaping finds the lines saying a value goes to the heap.
var escaping = regexp.MustCompile(`escapes to heap$|moved to heap`)

// gosays asks Go's compiler for its account of a program: escapes, refusals to inline, bounds.
func gosays(root, main string) (escapes, refused, bounds []string) {
	said, _ := command(root, nil, "go", "build", "-o", os.DevNull, "-gcflags=-m=2 -L -d=ssa/check_bce/debug=1", main)
	for _, l := range told(root, main, said) {
		if strings.HasSuffix(l, "Found IsInBounds") || strings.HasSuffix(l, "Found IsSliceInBounds") {
			bounds = append(bounds, l)
			continue
		}
		// the message of a trap, inlined at every checked operation, is not an allocation that happens
		if escaping.MatchString(l) && !strings.Contains(l, "rt.what") {
			escapes = append(escapes, l)
		}
		if strings.Contains(l, "cannot inline") {
			refused = append(refused, l)
		}
	}
	return escapes, refused, bounds
}

// inspect says what Go made of each workload already built by `bench`. DETAIL=1 lists the sites.
func inspect(root string, args []string) error {
	_, names := workloads(root, "jetstream", "jetstream3", "structures", "extended")
	slices.Sort(names)
	if len(args) > 0 {
		names = args
	}
	type inspectRow struct {
		name                     string
		ok                       bool
		found                    map[string]int64
		escapes, refused, bounds []string
		binMB                    float64
	}
	rows := make([]inspectRow, len(names))
	each(len(names), func(i int) {
		name := names[i]
		dir := filepath.Join(root, ".build", "jetstream", name)
		info, err := os.Stat(filepath.Join(dir, "program"))
		if err != nil {
			return
		}
		found := stats(execute(".", []string{"LANG_STATS=1"}, 600*time.Second, "", filepath.Join(dir, "program")).stderr)
		escapes, refused, bounds := gosays(root, filepath.Join(dir, "main.go"))
		rows[i] = inspectRow{
			name: name, ok: true, found: found,
			escapes: escapes, refused: refused, bounds: bounds,
			binMB: float64(info.Size()) / 1e6,
		}
	})
	fmt.Printf("%-12s %10s %7s %4s %8s %10s %7s %10s\n", "workload", "allocs", "MB", "gc", "escapes", "no inline", "bounds", "binary MB")
	for _, r := range rows {
		if !r.ok {
			continue
		}
		fmt.Printf("%-12s %10d %7.0f %4d %8d %10d %7d %10.1f\n", r.name, r.found["allocs"], float64(r.found["bytes"])/1e6, r.found["gc"],
			len(r.escapes), len(r.refused), len(r.bounds), r.binMB)
		if os.Getenv("DETAIL") != "" {
			why := map[string]int{}
			for _, l := range append(r.escapes, r.refused...) {
				_, rest, _ := strings.Cut(l, " ")
				why[rest]++
			}
			for _, c := range common(why, 25) {
				fmt.Printf("      %3dx %s\n", c.n, cut(c.text, 170))
			}
		}
	}
	return nil
}

// counted is a text and how often it was seen.
type counted struct {
	text string
	n    int
}

// common lists the most frequent texts first, ties in the order of the text.
func common(counts map[string]int, limit int) []counted {
	out := make([]counted, 0, len(counts))
	for t, n := range counts {
		out = append(out, counted{t, n})
	}
	slices.SortFunc(out, func(a, b counted) int {
		if a.n != b.n {
			return b.n - a.n
		}
		return strings.Compare(a.text, b.text)
	})
	return out[:min(limit, len(out))]
}

// measure builds each micro-benchmark and reports what Go's runtime saw, best of five.
func measure(root string, args []string) error {
	pgo, opt := false, ""
	var wanted []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--pgo":
			pgo = true
		case "--opt":
			if i+1 < len(args) {
				opt, i = args[i+1], i+1
			}
		default:
			wanted = append(wanted, args[i])
		}
	}
	langc, err := compiler(root)
	if err != nil {
		return err
	}
	build := filepath.Join(root, ".build")
	sources, err := filepath.Glob(filepath.Join(root, "bench", "*.ts"))
	if err != nil {
		return err
	}
	results := map[string]map[string]any{}
	for _, src := range sources {
		name := strings.TrimSuffix(filepath.Base(src), ".ts")
		if len(wanted) > 0 && !slices.ContainsFunc(wanted, func(w string) bool { return strings.Contains(name, w) }) {
			continue
		}
		folder := name
		if opt != "" {
			folder += "-" + opt
		}
		dir := filepath.Join(build, "bench", folder)
		var flags []string
		if pgo {
			flags = []string{"-pgo=" + filepath.Join(build, "default.pgo")}
		}
		if _, _, err := built(root, langc, src, dir, []string{"OPT=" + opt}, flags...); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		var found map[string]int64
		var out string
		empty, err := os.MkdirTemp("", "measure-")
		if err != nil {
			return err
		}
		for idx := range 5 {
			if idx > 0 {
				if entries, err := os.ReadDir(empty); err == nil {
					for _, e := range entries {
						_ = os.RemoveAll(filepath.Join(empty, e.Name()))
					}
				}
			}
			r := execute(empty, []string{"LANG_STATS=1"}, 600*time.Second, "", filepath.Join(dir, "program"))
			if r.code != 0 {
				os.RemoveAll(empty)
				return fmt.Errorf("%s: %s", name, cut(r.stderr, 800))
			}
			if s := stats(r.stderr); found == nil || s["ns"] < found["ns"] {
				found, out = s, cut(strings.TrimSpace(r.stdout), 40)
			}
		}
		os.RemoveAll(empty)
		ms, mb := float64(found["ns"])/1e6, float64(found["bytes"])/1e6
		results[name] = map[string]any{"ms": ms, "allocs": found["allocs"], "MB": mb, "gc": found["gc"], "out": out}
		fmt.Printf("%-18s %9.1f ms %10d allocs %9.1f MB  gc=%4d  -> %s\n", name, ms, found["allocs"], mb, found["gc"], out)
	}
	label := []string{opt}
	if opt == "" {
		label[0] = "all"
	}
	if pgo {
		label = append(label, "pgo")
	}
	data, err := json.MarshalIndent(results, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(build, "bench-"+strings.Join(label, "-")+".json"), data, 0o644)
}

// pgo profiles the benchmarks, merges the profiles and measures again with them.
func pgo(root string, _ []string) error {
	if err := measure(root, nil); err != nil {
		return err
	}
	sources, err := filepath.Glob(filepath.Join(root, "bench", "*.ts"))
	if err != nil {
		return err
	}
	var folders []string
	for _, src := range sources {
		folders = append(folders, filepath.Join(root, ".build", "bench", strings.TrimSuffix(filepath.Base(src), ".ts")))
	}
	merge := []string{"tool", "pprof", "-proto"}
	for _, dir := range folders {
		empty, err := os.MkdirTemp("", "pgo-")
		if err != nil {
			return err
		}
		profile := filepath.Join(dir, "cpu.out")
		r := execute(empty, []string{"LANG_CPUPROFILE=" + profile}, 600*time.Second, "", filepath.Join(dir, "program"))
		os.RemoveAll(empty)
		if r.code == 0 {
			merge = append(merge, profile)
		}
	}
	c := exec.Command("go", merge...)
	c.Dir = root
	merged, err := c.Output()
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(root, ".build", "default.pgo"), merged, 0o644); err != nil {
		return err
	}
	return measure(root, []string{"--pgo"})
}

// timing is one line of the compiler's account of its phases.
var timing = regexp.MustCompile(`(?m)^timing (\w+) ([\d.]+)`)

// phases are the compiler's, in order.
var phases = []string{"check", "rules", "emit", "refine"}

// row is what one program cost from source to result.
type row struct {
	name, failed       string
	ms                 map[string]float64
	rounds, lines      int
	gobuild, run, peak float64
}

// endToEnd times every program part by part and writes bench/endtoend.md.
func endToEnd(root string, args []string) error {
	work, err := os.MkdirTemp("", "endtoend-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	langc := filepath.Join(work, "langc")
	if said, err := command(root, nil, "go", "build", "-o", langc, "./compiler"); err != nil {
		return fmt.Errorf("%s", said)
	}
	var rows []row
	// one at a time: they are being timed
	for _, folder := range []string{"examples/run", "bench/jetstream", "bench/jetstream3", "bench/structures", "bench/apps", "bench/extended"} {
		sources, err := filepath.Glob(filepath.Join(root, folder, "*.ts"))
		if err != nil {
			return err
		}
		for _, src := range sources {
			name := strings.TrimSuffix(filepath.Base(src), ".ts")
			if len(args) == 0 || slices.Contains(args, name) {
				rows = append(rows, timed(root, langc, src, name))
			}
		}
	}
	good := slices.DeleteFunc(slices.Clone(rows), func(r row) bool { return r.failed != "" })
	out := []string{"# End to end", "", fmt.Sprintf("%d of %d programs. Times in ms, best of three runs.", len(good), len(rows)), ""}
	for _, r := range rows {
		if r.failed != "" {
			out = append(out, fmt.Sprintf("- **%s** failed: %s", r.name, r.failed))
		}
	}
	out = append(out, "", "## Where compiling goes", "", "| Phase | total s | mean ms | largest ms |", "|---|---|---|---|")
	for _, p := range append(slices.Clone(phases), "gobuild") {
		sum, largest := 0.0, 0.0
		for _, r := range good {
			v := r.ms[p]
			if p == "gobuild" {
				v = r.gobuild
			}
			sum, largest = sum+v, max(largest, v)
		}
		out = append(out, fmt.Sprintf("| %s | %.1f | %.0f | %.0f |", p, sum/1000, sum/float64(max(len(good), 1)), largest))
	}
	table := func(title string, key func(row) float64) {
		out = append(out, "", "## "+title, "", "| program | check | rules | emit | refine | go build | rounds | Go lines | run | peak MB |", "|---|---|---|---|---|---|---|---|---|---|")
		sorted := slices.Clone(good)
		slices.SortStableFunc(sorted, func(a, b row) int {
			switch {
			case key(a) > key(b):
				return -1
			case key(a) < key(b):
				return 1
			}
			return 0
		})
		for _, r := range sorted[:min(20, len(sorted))] {
			out = append(out, fmt.Sprintf("| %s | %.0f | %.0f | %.0f | %.0f | %.0f | %d | %d | %.0f | %.0f |",
				r.name, r.ms["check"], r.ms["rules"], r.ms["emit"], r.ms["refine"], r.gobuild, r.rounds, r.lines, r.run, r.peak))
		}
	}
	table("Slowest to compile", func(r row) float64 { return r.ms["check"] + r.ms["rules"] + r.ms["emit"] + r.ms["refine"] })
	table("Slowest to run", func(r row) float64 { return r.run })
	table("Most memory", func(r row) float64 { return r.peak })
	fmt.Println(strings.Join(out[:min(20, len(out))], "\n"))
	return os.WriteFile(filepath.Join(root, "bench", "endtoend.md"), []byte(strings.Join(out, "\n")+"\n"), 0o644)
}

// timed measures one program from source to result.
func timed(root, langc, src, name string) row {
	dir := filepath.Join(root, ".build", "endtoend", name)
	c := exec.Command(langc, "build", src)
	c.Env = append(os.Environ(), "LANG_ROOT="+root, "LANG_TIMINGS=1")
	var code, notes bytes.Buffer
	c.Stdout, c.Stderr = &code, &notes
	if err := c.Run(); err != nil {
		return row{name: name, failed: "compile"}
	}
	r := row{name: name, ms: map[string]float64{}, lines: strings.Count(code.String(), "\n")}
	for _, m := range timing.FindAllStringSubmatch(notes.String(), -1) {
		v, _ := strconv.ParseFloat(m[2], 64)
		if m[1] == "rounds" {
			r.rounds = max(r.rounds, int(v))
		} else {
			r.ms[m[1]] += v
		}
	}
	program, main := filepath.Join(dir, "program"), filepath.Join(dir, "main.go")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return row{name: name, failed: err.Error()}
	}
	if err := os.WriteFile(main, code.Bytes(), 0o644); err != nil {
		return row{name: name, failed: err.Error()}
	}
	start := time.Now()
	if _, err := command(root, nil, "go", "build", "-o", program, main); err != nil {
		return row{name: name, failed: "go build"}
	}
	r.gobuild = float64(time.Since(start).Microseconds()) / 1000
	for range 3 {
		empty, err := os.MkdirTemp("", "e2e-")
		if err != nil {
			return row{name: name, failed: err.Error()}
		}
		p := execute(empty, nil, 120*time.Second, "line one\nline two\n", program)
		os.RemoveAll(empty)
		if p.timedOut {
			return row{name: name, failed: "run: timed out"}
		}
		if p.code != 0 {
			return row{name: name, failed: "run"}
		}
		if took := float64(p.took.Microseconds()) / 1000; r.run == 0 || took < r.run {
			r.run = took
		}
		r.peak = float64(p.peak) / 1e6
	}
	return r
}
