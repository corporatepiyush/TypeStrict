// Profiles every program the same way, so that they can be read together: what stage two did and
// could not do, what Go says of the generated code, and where the time and memory go. One record
// per program in bench/profiles/, and the whole picture in bench/profiles/SUMMARY.md.
package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	gotoken "go/token"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// limit is how long a program may run while being profiled.
const limit = 20

// categories say what a function in a profile is doing; the first that matches.
var categories = []pair{
	{"collecting garbage", `^runtime\.(gc|scan|greyobject|findObject|markroot|sweep|bgsweep|bgscavenge|\(\*(gcWork|gcBits|mspan|mheap|sweepLocked|lfstack|scavenge)|wbBuf|typePointers|spanOf|tryDefer|\(\*spanInline|heapBits|\(\*gc|\(\*unwinder|putfull|trygetfull|getempty|handoff|drain|madvise|\(\*pageAlloc|\(\*fixalloc)|gcDrain|gcBgMark`},
	{"allocating", `^runtime\.(mallocgc|newobject|makeslice|growslice|\(\*mcache|\(\*mcentral|nextFree|memclr|makemap|rawstring|rawbyteslice|concatstring|slicebytetostring|stringtoslice|publicationBarrier|deductAssist|heapSetType|profilealloc|nextslicecap|roundupsize|acquirem|releasem|getMCache)|^runtime\.\(\*mspan\)\.(writeHeapBits|initHeapBits)`},
	{"boxing and type tests", `^runtime\.(convT|assert|typeassert|typehash|ifaceeq|efaceeq|interfaceSwitch|getitab|\(\*itab)`},
	{"copying memory", `^runtime\.(memmove|typedmemmove|typedslicecopy|duffcopy|bulkBarrier)|slices\.Clone`},
	{"waiting and scheduling", `^runtime\.(pthread|futex|usleep|kevent|semasleep|semawakeup|notesleep|notewakeup|findRunnable|findrunnable|schedule|park|stopm|startm|wakep|osyield|procyield|lock2|unlock2|stealWork|runq|netpoll|libcCall|asmcgocall|systemstack|mcall|gosched|morestack|newstack|copystack|adjustframe)|^syscall\.|internal/runtime/syscall`},
	{"lists", `^lang/rt\.(List|Filled|Generate|Range|ListOf|listWithRoom|Zip|Enumerate|Chunk|Somes)`},
	{"dictionaries", `^lang/rt\.(Dict|\(\*node|\(\*dnode|node|dict|leaf|branch|insert|remove)`},
	{"comparisons and sorting", `^slices\.|^sort\.|^cmp\.|^lang/rt\.(Ord|Derive|sortPlain)|^internal/runtime/maps|^runtime\.map`},
	{"text", `^(strings|strconv|fmt|unicode|reflect|bytes|internal/fmtsort|internal/strconv)\.|^lang/rt\.(Text|Show|showValue|Int\.Show|Join|Split|.*Builder)|^internal/bytealg`},
	{"checks on every step", `^lang/rt\.(Check|Int\.|Integer|Trap|overflow)`},
	{"the program's own code", `^main\.`},
	{"the rest of the library", `^lang/rt\.`},
}

// matchers are the categories' patterns, compiled once.
var matchers = func() []*regexp.Regexp {
	out := make([]*regexp.Regexp, len(categories))
	for i, c := range categories {
		out[i] = regexp.MustCompile(c.text)
	}
	return out
}()

// category names what a function is doing.
func category(function string) string {
	for i, m := range matchers {
		if m.MatchString(function) {
			return categories[i].name
		}
	}
	if strings.HasPrefix(function, "runtime") {
		return "other runtime"
	}
	return "other"
}

// record is what is kept of one program, in the form the records on disk already have.
type record struct {
	Name                string             `json:"name"`
	Kind                string             `json:"kind"`
	Failed              string             `json:"failed,omitempty"`
	WhyCopies           []string           `json:"why_copies"`
	InPlace             int                `json:"in_place"`
	GoLines             int                `json:"go_lines"`
	ConditionalClosures int                `json:"conditional_closures"`
	OtherClosures       int                `json:"other_closures"`
	LoopsWithCheck      int                `json:"loops_with_check"`
	BinaryMB            float64            `json:"binary_mb"`
	Escapes             [][]any            `json:"escapes"`
	NotInlined          [][]any            `json:"not_inlined"`
	NEscapes            int                `json:"n_escapes"`
	NNotInlined         int                `json:"n_not_inlined"`
	NBounds             int                `json:"n_bounds"`
	TimedOut            bool               `json:"timed_out,omitempty"`
	Exit                int                `json:"exit,omitempty"`
	Runs                int                `json:"runs"`
	MS                  float64            `json:"ms"`
	Allocs              int64              `json:"allocs"`
	MB                  float64            `json:"mb"`
	GCs                 int64              `json:"gcs"`
	CPUTotal            string             `json:"cpu_total,omitempty"`
	CPU                 [][]any            `json:"cpu,omitempty"`
	Shares              map[string]float64 `json:"shares,omitempty"`
	CPUMS               float64            `json:"cpu_ms,omitempty"`
	AllocatedBy         [][]any            `json:"allocated_by,omitempty"`
	NodeMS              float64            `json:"node_ms,omitempty"`
}

// sample is one line of a profile's table.
type sample struct {
	function, size string
	percent        float64
}

// topLine reads a line of `pprof -top`.
var topLine = regexp.MustCompile(`^\s*(\S+)\s+([\d.]+)%\s+[\d.]+%\s+\S+\s+[\d.]+%\s+(.*?)(?: \(inline\))?$`)

// top asks pprof for the heaviest functions of some profiles.
func top(root, binary string, profiles []string, flags ...string) (rows []sample, total string) {
	args := append([]string{"tool", "pprof", "-top", "-nodecount=400", "-nodefraction=0"}, flags...)
	c := exec.Command("go", append(append(args, binary), profiles...)...)
	c.Dir = root
	out, _ := c.Output()
	for line := range strings.SplitSeq(string(out), "\n") {
		if m := topLine.FindStringSubmatch(line); m != nil {
			percent, _ := strconv.ParseFloat(m[2], 64)
			rows = append(rows, sample{m[3], m[1], percent})
		} else if strings.HasPrefix(line, "Showing nodes") || strings.HasPrefix(line, "Duration") {
			total += line + " "
		}
	}
	return rows, total
}

// Patterns that make two lines of Go's report the same complaint.
var (
	quotedText  = regexp.MustCompile("\"[^\"]*\"|`[^`]*`|\\b\\d+\\b")
	linePrefix  = regexp.MustCompile(`^\S+:\d+:\d+: `)
	whichFunc   = regexp.MustCompile(`cannot inline [^:]+:`)
	closureRE   = regexp.MustCompile(`func\(\) [^{\n]+\{\n\s*(?:if|switch)`)
	cpuTotal    = regexp.MustCompile(`of ([\d.]+)(ms|s|mins) total`)
	ownedCallRE = regexp.MustCompile(`\.\w+Owned\(`)
)

// countClosures parses generated Go code and accurately counts conditional IIFEs
// (zero-argument function literals starting with if/switch) and all other function
// literals without false positives from function types or negative subtraction drift.
func countClosures(code string) (cond, other int) {
	fset := gotoken.NewFileSet()
	f, err := parser.ParseFile(fset, "", code, 0)
	if err != nil {
		return len(closureRE.FindAllString(code, -1)), 0
	}
	ast.Inspect(f, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncLit)
		if !ok {
			return true
		}
		isCond := false
		if fn.Type.Params != nil && len(fn.Type.Params.List) == 0 && fn.Body != nil && len(fn.Body.List) > 0 {
			switch fn.Body.List[0].(type) {
			case *ast.IfStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt:
				isCond = true
			}
		}
		if isCond {
			cond++
		} else {
			other++
		}
		return true
	})
	return cond, other
}

// pairs turns counts into the [text, count] lists the records hold.
func pairs(counts []counted) [][]any {
	out := [][]any{}
	for _, c := range counts {
		out = append(out, []any{c.text, c.n})
	}
	return out
}

// preparedProfile holds the parallel-compiled artifacts (main.go, program binary, and
// Go compiler escape/inline/bounds reports) ready for serial, uncontended CPU/heap profiling.
type preparedProfile struct {
	name, kind, src, dir string
	rec                  record
}

// prepareProfile compiles one program and runs `gosays` (safe to run concurrently across workers).
func prepareProfile(root, langc, kind, src string) preparedProfile {
	name := strings.TrimSuffix(filepath.Base(src), ".ts")
	dir := filepath.Join(root, ".build", "profile", name)
	pp := preparedProfile{name: name, kind: kind, src: src, dir: dir, rec: record{Name: name, Kind: kind, WhyCopies: []string{}}}
	if err := os.RemoveAll(dir); err != nil {
		pp.rec.Failed = err.Error()
		return pp
	}
	code, notes, err := built(root, langc, src, dir, []string{"REFINE_EXPLAIN=1"})
	if err != nil {
		pp.rec.Failed = cut(err.Error(), 320)
		return pp
	}
	for l := range strings.SplitSeq(notes, "\n") {
		if why, ok := strings.CutPrefix(l, "copies: "); ok {
			pp.rec.WhyCopies = append(pp.rec.WhyCopies, why)
		}
	}
	pp.rec.InPlace = len(ownedCallRE.FindAllString(code, -1))
	pp.rec.GoLines = strings.Count(code, "\n")
	pp.rec.ConditionalClosures, pp.rec.OtherClosures = countClosures(code)
	pp.rec.LoopsWithCheck = strings.Count(code, "rt.Check(")
	program := filepath.Join(dir, "program")
	if info, err := os.Stat(program); err == nil {
		pp.rec.BinaryMB = round(float64(info.Size()) / 1e6)
	}
	escapes, refused, bounds := gosays(root, filepath.Join(dir, "main.go"))
	kinds := func(lines []string, limit int) [][]any {
		counts := map[string]int{}
		for _, l := range lines {
			text := whichFunc.ReplaceAllString(l, "cannot inline:")
			counts[quotedText.ReplaceAllString(linePrefix.ReplaceAllString(text, ""), "_")]++
		}
		return pairs(common(counts, limit))
	}
	pp.rec.Escapes, pp.rec.NotInlined = kinds(escapes, 12), kinds(refused, 8)
	pp.rec.NEscapes, pp.rec.NNotInlined, pp.rec.NBounds = len(escapes), len(refused), len(bounds)
	return pp
}

// runProfiled executes an already-built program serially under CPU and heap profiling.
func runProfiled(root string, pp preparedProfile, baselines map[string]baselineRow) record {
	rec := pp.rec
	if rec.Failed != "" {
		return rec
	}
	dir := pp.dir
	program := filepath.Join(dir, "program")

	// run until there is a second of samples, or the limit
	var cpu []string
	var spent time.Duration
	var first map[string]int64
	for rec.Runs < 40 && (rec.Runs == 0 || spent < time.Second) {
		prof := filepath.Join(dir, fmt.Sprintf("cpu%d", rec.Runs))
		env := []string{"LANG_STATS=1", "LANG_CPUPROFILE=" + prof, fmt.Sprintf("LANG_TIMELIMIT=%d", limit)}
		if rec.Runs == 0 {
			env = append(env, "LANG_MEMPROFILE="+filepath.Join(dir, "mem"))
		}
		r := execute(dir, env, (limit+10)*time.Second, "line one\nline two\n", program)
		if r.timedOut {
			rec.TimedOut = true
			break
		}
		spent += r.took
		rec.Runs++
		if _, err := os.Stat(prof); err == nil {
			cpu = append(cpu, prof)
		}
		if r.code == 124 {
			rec.TimedOut = true
		}
		if len(first) == 0 {
			first = stats(r.stderr)
		}
		if r.code != 0 && r.code != 124 {
			rec.Exit = r.code
			break
		}
		if rec.TimedOut {
			break
		}
	}
	rec.MS, rec.Allocs = round(float64(first["ns"])/1e6), first["allocs"]
	rec.MB, rec.GCs = round(float64(first["bytes"])/1e6), first["gc"]
	if len(cpu) > 0 {
		rows, total := top(root, program, cpu)
		rec.CPUTotal = strings.TrimSpace(total)
		for _, s := range rows[:min(15, len(rows))] {
			rec.CPU = append(rec.CPU, []any{s.function, s.percent})
		}
		rec.Shares = map[string]float64{}
		for _, s := range rows {
			rec.Shares[category(s.function)] += s.percent
		}
		for k, v := range rec.Shares {
			rec.Shares[k] = round(v)
		}
		if m := cpuTotal.FindStringSubmatch(total); m != nil {
			v, _ := strconv.ParseFloat(m[1], 64)
			switch m[2] {
			case "ms":
				rec.CPUMS = v
			case "s":
				rec.CPUMS = v * 1000
			case "mins":
				rec.CPUMS = v * 60000
			}
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "mem")); err == nil {
		rows, _ := top(root, program, []string{filepath.Join(dir, "mem")}, "-sample_index=alloc_space")
		for _, s := range rows[:min(8, len(rows))] {
			if s.percent > 0 {
				rec.AllocatedBy = append(rec.AllocatedBy, []any{s.function, s.percent, s.size})
			}
		}
	}
	js := strings.TrimSuffix(pp.src, ".ts") + ".js"
	if _, err := os.Stat(js); err == nil && !rec.TimedOut {
		suite := filepath.Base(filepath.Dir(pp.src))
		if b, ok := baselines[suite+"/"+pp.name]; ok && b.hasNode {
			rec.NodeMS = round(b.nodeMS)
		}
		if rec.NodeMS == 0 {
			if _, err := exec.LookPath("node"); err == nil {
				r := execute(root, nil, 600*time.Second, "", "node", js)
				rec.NodeMS = round(float64(r.took.Microseconds()) / 1000)
			}
		}
	}
	return rec
}

// round keeps one decimal place without float->string->float allocations.
func round(v float64) float64 {
	return math.Round(v*10) / 10
}

// number reads a number of a record, however it was decoded.
func number(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	}
	return 0
}

// grouped writes a count with a comma every three digits.
func grouped(n int64) string {
	s := strconv.FormatInt(n, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// writeRecord writes one program's page and its data.
func writeRecord(folder string, r record) error {
	lines := []string{fmt.Sprintf("# %s (%s)", r.Name, r.Kind), ""}
	if r.Failed != "" {
		lines = append(lines, r.Failed)
	} else {
		head := ""
		if r.TimedOut {
			head = fmt.Sprintf("TIMED OUT after %d s. ", limit)
		}
		node := ""
		if r.NodeMS > 0 {
			node = fmt.Sprintf(", node %.1f ms (with start-up)", r.NodeMS)
		}
		lines = append(lines, fmt.Sprintf("%s%.1f ms%s; %s allocations, %.1f MB, %d collections.", head, r.MS, node, grouped(r.Allocs), r.MB, r.GCs),
			fmt.Sprintf("Generated: %d lines, binary %.1f MB, %d updates in place, %d copying, %d closures for conditionals.", r.GoLines, r.BinaryMB, r.InPlace, len(r.WhyCopies), r.ConditionalClosures),
			fmt.Sprintf("Go: %d escapes, %d functions not inlined, %d bounds checks.", r.NEscapes, r.NNotInlined, r.NBounds))
		if len(r.WhyCopies) > 0 {
			lines = append(lines, "", "## Updates that copy")
			for _, w := range r.WhyCopies {
				lines = append(lines, "- "+w)
			}
		}
		if len(r.Shares) > 0 {
			lines = append(lines, "", fmt.Sprintf("## Time (%s)", r.CPUTotal))
			shares := make([]sample, 0, len(r.Shares))
			for k, v := range r.Shares {
				shares = append(shares, sample{function: k, percent: v})
			}
			slices.SortFunc(shares, heaviest)
			for _, s := range shares {
				if s.percent >= 1 {
					lines = append(lines, fmt.Sprintf("- %5.1f%% %s", s.percent, s.function))
				}
			}
			lines = append(lines, "")
			for _, c := range r.CPU {
				if number(c[1]) >= 1 {
					lines = append(lines, fmt.Sprintf("- %5.1f%% `%v`", number(c[1]), c[0]))
				}
			}
		}
		if len(r.AllocatedBy) > 0 {
			lines = append(lines, "", "## Allocated by")
			for _, a := range r.AllocatedBy {
				lines = append(lines, fmt.Sprintf("- %5.1f%% (%v) `%v`", number(a[1]), a[2], a[0]))
			}
		}
		for _, part := range []struct {
			title string
			rows  [][]any
		}{{"Escapes", r.Escapes}, {"Not inlined", r.NotInlined}} {
			if len(part.rows) == 0 {
				continue
			}
			lines = append(lines, "", "## "+part.title)
			for _, row := range part.rows {
				lines = append(lines, fmt.Sprintf("- %.0f× %s", number(row[1]), cut(fmt.Sprint(row[0]), 160)))
			}
		}
	}
	if err := os.WriteFile(filepath.Join(folder, r.Name+".md"), []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		return err
	}
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(folder, r.Name+".json"), data, 0o644)
}

// heaviest orders samples by share, largest first, then by name.
func heaviest(a, b sample) int {
	switch {
	case a.percent > b.percent:
		return -1
	case a.percent < b.percent:
		return 1
	}
	return strings.Compare(a.function, b.function)
}

// Patterns that make two reasons for a copy, or two generated names, the same.
var (
	typeArgsRE  = regexp.MustCompile(`\[.*`)
	backticked  = regexp.MustCompile("`[^`]*`")
	fieldOf     = regexp.MustCompile(`field \w+ of `)
	generatedRE = regexp.MustCompile(`(&?)\b[\w.]+__[\w.]+`)
)

// summarise reads every record and writes the whole picture.
func summarise(folder string) error {
	files, err := filepath.Glob(filepath.Join(folder, "*.json"))
	if err != nil {
		return err
	}
	var all, ok, measured []record
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		var r record
		if err := json.Unmarshal(data, &r); err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		all = append(all, r)
		if r.Failed == "" {
			ok = append(ok, r)
			if r.CPUMS >= 200 {
				measured = append(measured, r)
			}
		}
	}
	out := []string{"# What the profiles show", "",
		fmt.Sprintf("%d programs; %d built and ran; %d had at least 200 ms of CPU samples, and only those count towards the shares of time.", len(all), len(ok), len(measured)), "",
		"## Where time goes", "", "| Doing | mean share | programs where it is over 25% |", "|---|---|---|"}
	mean := map[string]float64{}
	functions := map[string]float64{}
	for _, r := range measured {
		for k, v := range r.Shares {
			mean[k] += v / float64(len(measured))
		}
		for _, c := range r.CPU {
			functions[typeArgsRE.ReplaceAllString(fmt.Sprint(c[0]), "[…]")] += number(c[1]) / float64(len(measured))
		}
	}
	ranked := func(m map[string]float64) []sample {
		s := make([]sample, 0, len(m))
		for k, v := range m {
			s = append(s, sample{function: k, percent: v})
		}
		slices.SortFunc(s, heaviest)
		return s
	}
	for _, s := range ranked(mean) {
		if s.percent < 0.05 {
			continue
		}
		var heavy []record
		for _, r := range measured {
			if r.Shares[s.function] > 25 {
				heavy = append(heavy, r)
			}
		}
		slices.SortStableFunc(heavy, func(a, b record) int {
			return heaviest(sample{percent: a.Shares[s.function]}, sample{percent: b.Shares[s.function]})
		})
		var names []string
		for _, r := range heavy[:min(14, len(heavy))] {
			names = append(names, r.Name)
		}
		more := ""
		if len(heavy) > 14 {
			more = " …"
		}
		out = append(out, fmt.Sprintf("| %s | %.1f%% | %d: %s%s |", s.function, s.percent, len(heavy), strings.Join(names, ", "), more))
	}
	out = append(out, "", "## Hottest library and runtime functions, mean share", "")
	var hottest []string
	for _, s := range ranked(functions) {
		if !strings.HasPrefix(s.function, "main.") && len(hottest) < 30 {
			hottest = append(hottest, fmt.Sprintf("- %4.1f%% `%s`", s.percent, s.function))
		}
	}
	out = append(out, hottest...)
	reasons := map[string]map[string]bool{}
	for _, r := range ok {
		for _, w := range r.WhyCopies {
			why := w
			if i := strings.LastIndex(w, "which is shared: "); i >= 0 {
				why = w[i+len("which is shared: "):]
			} else if _, after, found := strings.Cut(w, "`: "); found {
				why = after
			}
			why = fieldOf.ReplaceAllString(backticked.ReplaceAllString(why, "`…`"), "field of ")
			if reasons[why] == nil {
				reasons[why] = map[string]bool{}
			}
			reasons[why][r.Name] = true
		}
	}
	names := func(set map[string]bool, limit int) string {
		list := make([]string, 0, len(set))
		for n := range set {
			list = append(list, n)
		}
		slices.Sort(list)
		return strings.Join(list[:min(limit, len(list))], ", ")
	}
	sizes := map[string]int{}
	for why, set := range reasons {
		sizes[why] = len(set)
	}
	out = append(out, "", "## Why updates still copy (the first cause in each chain)", "")
	for _, c := range common(sizes, len(sizes)) {
		out = append(out, fmt.Sprintf("- %3d programs: %s  \n      %s", c.n, c.text, names(reasons[c.text], 10)))
	}
	for _, part := range []struct {
		title string
		rows  func(record) [][]any
		count int
	}{{"What escapes to the heap", func(r record) [][]any { return r.Escapes }, 20}, {"Why functions are not inlined", func(r record) [][]any { return r.NotInlined }, 10}} {
		total, where := map[string]int{}, map[string]map[string]bool{}
		for _, r := range ok {
			for _, row := range part.rows(r) {
				text := generatedRE.ReplaceAllString(fmt.Sprint(row[0]), "${1}name")
				total[text] += int(number(row[1]))
				if where[text] == nil {
					where[text] = map[string]bool{}
				}
				where[text][r.Name] = true
			}
		}
		out = append(out, "", "## "+part.title, "")
		for _, c := range common(total, part.count) {
			out = append(out, fmt.Sprintf("- %d× in %d programs: %s", c.n, len(where[c.text]), cut(c.text, 150)))
		}
	}
	table := func(title string, key func(record) float64, rows []record) {
		out = append(out, "", "## "+title, "", "| program | ms | node ms | MB | allocations | in place | copying |", "|---|---|---|---|---|---|---|")
		sorted := slices.Clone(rows)
		slices.SortStableFunc(sorted, func(a, b record) int { return heaviest(sample{percent: key(a)}, sample{percent: key(b)}) })
		for _, r := range sorted[:min(25, len(sorted))] {
			ms, node := fmt.Sprintf("%.1f", r.MS), ""
			if r.TimedOut {
				ms = fmt.Sprintf("> %ds", limit)
			}
			if r.NodeMS > 0 {
				node = fmt.Sprintf("%.1f", r.NodeMS)
			}
			out = append(out, fmt.Sprintf("| %s | %s | %s | %.1f | %s | %d | %d |", r.Name, ms, node, r.MB, grouped(r.Allocs), r.InPlace, len(r.WhyCopies)))
		}
	}
	slowest := func(r record) float64 {
		if r.TimedOut {
			return limit * 1000
		}
		return r.MS
	}
	table("Slowest", slowest, ok)
	table("Most allocated", func(r record) float64 { return r.MB }, ok)
	against := slices.DeleteFunc(slices.Clone(ok), func(r record) bool { return r.NodeMS == 0 && !r.TimedOut })
	table("Worst against Node", func(r record) float64 {
		if r.TimedOut {
			return limit * 1000
		}
		return r.MS / max(r.NodeMS, 1)
	}, against)
	var failed []string
	for _, r := range all {
		if r.Failed != "" {
			failed = append(failed, fmt.Sprintf("- %s: %s", r.Name, cut(r.Failed, 200)))
		}
	}
	if len(failed) > 0 {
		out = append(append(out, "", "## Failed", ""), failed...)
	}
	return os.WriteFile(filepath.Join(folder, "SUMMARY.md"), []byte(strings.Join(out, "\n")+"\n"), 0o644)
}

// profileAll profiles the programs named, or all of them, and rewrites the summary.
func profileAll(root string, args []string) error {
	folder := filepath.Join(root, "bench", "profiles")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	only := slices.Contains(args, "--summary")
	benchOnly := slices.Contains(args, "--bench")
	wanted := slices.DeleteFunc(slices.Clone(args), func(a string) bool { return strings.HasPrefix(a, "--") })
	if !only {
		langc, err := compiler(root)
		if err != nil {
			return err
		}
		baselines, _ := loadBaselines(filepath.Join(filepath.Dir(root), "benchmarks", "baselines.csv"))
		groups := []pair{{"structure", "bench/structures"}, {"workload", "bench/jetstream"}, {"jetstream3", "bench/jetstream3"}, {"example", "examples/run"}, {"app", "bench/apps"}, {"extended", "bench/extended"}}
		if benchOnly {
			groups = []pair{{"jetstream3", "bench/jetstream3"}, {"workload", "bench/jetstream"}, {"app", "bench/apps"}, {"structure", "bench/structures"}, {"extended", "bench/extended"}}
		}
		type target struct{ kind, src string }
		var targets []target
		for _, group := range groups {
			sources, err := filepath.Glob(filepath.Join(root, group.text, "*.ts"))
			if err != nil {
				return err
			}
			for _, src := range sources {
				name := strings.TrimSuffix(filepath.Base(src), ".ts")
				if len(wanted) > 0 && !slices.ContainsFunc(wanted, func(w string) bool { return strings.Contains(name, w) }) {
					continue
				}
				targets = append(targets, target{group.name, src})
			}
		}
		// Compile and run Go escape/inline analysis in parallel across all cores, then execute
		// the timed CPU/heap profiles serially so programs never contend with each other.
		prepared := make([]preparedProfile, len(targets))
		each(len(targets), func(i int) {
			prepared[i] = prepareProfile(root, langc, targets[i].kind, targets[i].src)
		})
		for _, pp := range prepared {
			r := runProfiled(root, pp, baselines)
			if err := writeRecord(folder, r); err != nil {
				return err
			}
			note := ""
			if r.TimedOut {
				note = " timed out"
			}
			fmt.Printf("%-40s %s %.1f%s\n", pp.name, cut(r.Failed, 80), r.MS, note)
		}
	}
	return summarise(folder)
}
