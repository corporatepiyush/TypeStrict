// Measures execution time and peak resident memory across Node.js, Bun.js, hand-optimized
// plain Go, and compiled TypeStrict binaries, verifying output parity and writing versioned CSVs.
//
// Node.js, Bun.js, and plain Go baselines are executed ONCE per benchmark and persisted in
// benchmarks/baselines.csv. Subsequent runs reuse those saved baselines and only rebuild and
// benchmark TypeStrict (multiple runs) to track compiler improvements over time:
//   - benchmarks/baselines.csv          : frozen 1x Node, Bun, and plain Go measurements
//   - benchmarks/runtime_comparison.csv : latest full 4-way snapshot (updates TypeStrict columns)
//   - benchmarks/compiler_progress.csv  : wide side-by-side table adding/updating one column group per compiler label
//   - benchmarks/runtime_history.csv    : append-only timestamped & commit-tagged vertical history log
package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// findBun locates the bun executable in PATH or ~/.bun/bin/bun.
func findBun() string {
	if p, err := exec.LookPath("bun"); err == nil {
		return p
	}
	if home, err := os.UserHomeDir(); err == nil {
		p := filepath.Join(home, ".bun", "bin", "bun")
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// gitShortSHA returns the current short git commit hash or "unknown".
func gitShortSHA(repo string) string {
	out, err := command(repo, nil, "git", "rev-parse", "--short", "HEAD")
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(out)
}

// runStats summarizes repeated executions of one command.
type runStats struct {
	ok       bool
	minMS    float64
	medianMS float64
	peakMB   float64
	stdout   string
	problem  string
}

// sampleRuns executes a program `runs` times in one reused temp directory (cleaned between
// runs), returning min/median ms and max peak RSS (MiB).
func sampleRuns(runs int, limit time.Duration, env []string, name string, args ...string) runStats {
	times := make([]float64, 0, runs)
	var peak int64
	var lastOut string
	empty, err := os.MkdirTemp("", "csvbench-")
	if err != nil {
		return runStats{problem: err.Error()}
	}
	defer os.RemoveAll(empty)
	for idx := range runs {
		if idx > 0 {
			if entries, err := os.ReadDir(empty); err == nil {
				for _, e := range entries {
					_ = os.RemoveAll(filepath.Join(empty, e.Name()))
				}
			}
		}
		r := execute(empty, env, limit, "", name, args...)
		if r.timedOut {
			return runStats{problem: "timed out"}
		}
		if r.code != 0 {
			return runStats{problem: cut(strings.TrimSpace(r.stderr), 200)}
		}
		ms := float64(r.took.Microseconds()) / 1000.0
		times = append(times, ms)
		if r.peak > peak {
			peak = r.peak
		}
		lastOut = strings.TrimSpace(r.stdout)
	}
	slices.Sort(times)
	med := times[len(times)/2]
	if len(times)%2 == 0 && len(times) > 0 {
		med = (times[len(times)/2-1] + times[len(times)/2]) / 2.0
	}
	return runStats{
		ok:       true,
		minMS:    times[0],
		medianMS: med,
		peakMB:   float64(peak) / (1024.0 * 1024.0),
		stdout:   lastOut,
	}
}

// baselineRow caches the one-time Node.js, Bun.js, and plain-Go measurements for a benchmark.
// Fields ordered by alignment descending (96B instead of 112B: eliminates 16B struct padding).
type baselineRow struct {
	suite, program string
	nodeMS, nodeMB float64
	bunMS, bunMB   float64
	goMS, goMB     float64
	goBinMB        float64
	hasNode        bool
	hasBun         bool
	hasGo          bool
}

var baselineHeader = []string{
	"suite", "program",
	"node_ms", "node_peak_rss_mib",
	"bun_ms", "bun_peak_rss_mib",
	"go_ms", "go_peak_rss_mib", "go_binary_mb",
}

func parseOptFloat(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// loadBaselines reads cached single-run Node/Bun/Go baselines keyed by "suite/program".
func loadBaselines(path string) (map[string]baselineRow, error) {
	out := map[string]baselineRow{}
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	for i, r := range rows {
		if i == 0 || len(r) < 9 {
			continue
		}
		var b baselineRow
		b.suite, b.program = r[0], r[1]
		b.nodeMS, b.hasNode = parseOptFloat(r[2])
		b.nodeMB, _ = parseOptFloat(r[3])
		b.bunMS, b.hasBun = parseOptFloat(r[4])
		b.bunMB, _ = parseOptFloat(r[5])
		b.goMS, b.hasGo = parseOptFloat(r[6])
		b.goMB, _ = parseOptFloat(r[7])
		b.goBinMB, _ = parseOptFloat(r[8])
		out[b.suite+"/"+b.program] = b
	}
	return out, nil
}

// saveBaselines writes the cached Node/Bun/Go baselines sorted by suite and program.
func saveBaselines(path string, items map[string]baselineRow) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	keys := make([]string, 0, len(items))
	for k := range items {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	if err := w.Write(baselineHeader); err != nil {
		return err
	}
	for _, k := range keys {
		b := items[k]
		row := []string{
			b.suite, b.program,
			fmtFloat(b.hasNode, b.nodeMS, 2),
			fmtFloat(b.hasNode, b.nodeMB, 2),
			fmtFloat(b.hasBun, b.bunMS, 2),
			fmtFloat(b.hasBun, b.bunMB, 2),
			fmtFloat(b.hasGo, b.goMS, 2),
			fmtFloat(b.hasGo, b.goMB, 2),
			fmtFloat(b.hasGo, b.goBinMB, 2),
		}
		if err := w.Write(row); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

// progressUpdate holds the TypeStrict numbers for one program under one compiler label.
type progressUpdate struct {
	suite, program string
	base           baselineRow
	tsOK           bool
	tsMS           float64
	tsMB           float64
	tsAllocMB      float64
}

// updateProgressCSV maintains a wide side-by-side CSV with fixed Node/Bun/Go baseline columns
// on the left and one column group (`<label>_ts_ms`, `<label>_ts_mem_mib`, `<label>_ts_alloc_mb`)
// per compiler version on the right. Re-running with the same label updates those columns in place.
func updateProgressCSV(path, label string, updates []progressUpdate) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	fixedCols := []string{
		"suite", "program",
		"node_ms", "node_mem_mib",
		"bun_ms", "bun_mem_mib",
		"go_ms", "go_mem_mib",
	}
	var header []string
	// existing maps "suite/program" -> colName -> value
	existing := map[string]map[string]string{}
	var order []string
	if f, err := os.Open(path); err == nil {
		rows, rerr := csv.NewReader(f).ReadAll()
		f.Close()
		if rerr == nil && len(rows) > 0 {
			header = rows[0]
			for _, r := range rows[1:] {
				if len(r) < 2 {
					continue
				}
				key := r[0] + "/" + r[1]
				m := map[string]string{}
				for idx, col := range header {
					if idx < len(r) {
						m[col] = r[idx]
					}
				}
				if _, seen := existing[key]; !seen {
					order = append(order, key)
				}
				existing[key] = m
			}
		}
	}
	if len(header) == 0 {
		header = append(header, fixedCols...)
	} else {
		for _, fc := range fixedCols {
			if !slices.Contains(header, fc) {
				header = append(header, fc)
			}
		}
	}
	msCol := label + "_ts_ms"
	memCol := label + "_ts_mem_mib"
	allocCol := label + "_ts_alloc_mb"
	for _, col := range []string{msCol, memCol, allocCol} {
		if !slices.Contains(header, col) {
			header = append(header, col)
		}
	}
	for _, u := range updates {
		key := u.suite + "/" + u.program
		m := existing[key]
		if m == nil {
			m = map[string]string{}
			existing[key] = m
			order = append(order, key)
		}
		m["suite"] = u.suite
		m["program"] = u.program
		m["node_ms"] = fmtFloat(u.base.hasNode, u.base.nodeMS, 2)
		m["node_mem_mib"] = fmtFloat(u.base.hasNode, u.base.nodeMB, 2)
		m["bun_ms"] = fmtFloat(u.base.hasBun, u.base.bunMS, 2)
		m["bun_mem_mib"] = fmtFloat(u.base.hasBun, u.base.bunMB, 2)
		m["go_ms"] = fmtFloat(u.base.hasGo, u.base.goMS, 2)
		m["go_mem_mib"] = fmtFloat(u.base.hasGo, u.base.goMB, 2)
		m[msCol] = fmtFloat(u.tsOK, u.tsMS, 2)
		m[memCol] = fmtFloat(u.tsOK, u.tsMB, 2)
		m[allocCol] = fmtFloat(u.tsOK, u.tsAllocMB, 2)
	}
	slices.Sort(order)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	if err := w.Write(header); err != nil {
		return err
	}
	row := make([]string, len(header))
	for _, key := range order {
		m := existing[key]
		for i, col := range header {
			row[i] = m[col]
		}
		if err := w.Write(row); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

// fmtFloat formats a non-negative metric or empty string when unavailable.
func fmtFloat(ok bool, v float64, decimals int) string {
	if !ok {
		return ""
	}
	return strconv.FormatFloat(v, 'f', decimals, 64)
}

// fmtRatio formats a/b when both are positive.
func fmtRatio(okA, okB bool, a, b float64) string {
	if !okA || !okB || b <= 0 {
		return ""
	}
	return strconv.FormatFloat(a/b, 'f', 2, 64)
}

// appendHistory appends versioned snapshot rows to the append-only history CSV.
func appendHistory(path string, header []string, rows [][]string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	needHeader := false
	if info, err := os.Stat(path); os.IsNotExist(err) || (err == nil && info.Size() == 0) {
		needHeader = true
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	if needHeader {
		if err := w.Write(header); err != nil {
			return err
		}
	}
	for _, r := range rows {
		if err := w.Write(r); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

// csvBench benchmarks all workloads: Node.js, Bun.js, and plain Go are executed ONCE and cached
// in benchmarks/baselines.csv; TypeStrict is rebuilt and measured `--runs` times on every invocation.
func csvBench(root string, args []string) error {
	repo := filepath.Dir(root)
	outPath := filepath.Join(repo, "benchmarks", "runtime_comparison.csv")
	baselinePath := filepath.Join(repo, "benchmarks", "baselines.csv")
	progressPath := filepath.Join(repo, "benchmarks", "compiler_progress.csv")
	historyPath := filepath.Join(repo, "benchmarks", "runtime_history.csv")
	recordHistory := false
	refreshBaselines := false
	label := "baseline"
	runs := 5
	if n, err := strconv.Atoi(os.Getenv("RUNS")); err == nil && n > 0 {
		runs = n
	}
	suites := []string{"jetstream3", "jetstream", "apps", "structures", "extended"}
	var wanted []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--out":
			if i+1 < len(args) {
				outPath, i = args[i+1], i+1
			}
		case "--baselines":
			if i+1 < len(args) {
				baselinePath, i = args[i+1], i+1
			}
		case "--progress":
			if i+1 < len(args) {
				progressPath, i = args[i+1], i+1
			}
		case "--refresh-baselines":
			refreshBaselines = true
		case "--history":
			if i+1 < len(args) {
				historyPath, i = args[i+1], i+1
			}
		case "--record-history":
			recordHistory = true
		case "--label":
			if i+1 < len(args) {
				label, i = args[i+1], i+1
			}
		case "--runs":
			if i+1 < len(args) {
				n, err := strconv.Atoi(args[i+1])
				if err != nil || n < 1 {
					return fmt.Errorf("bad --runs value: %s", args[i+1])
				}
				runs, i = n, i+1
			}
		case "--suites":
			if i+1 < len(args) {
				suites, i = strings.Split(args[i+1], ","), i+1
			}
		default:
			wanted = append(wanted, args[i])
		}
	}
	langc, err := compiler(root)
	if err != nil {
		return err
	}
	baselines, err := loadBaselines(baselinePath)
	if err != nil {
		return err
	}
	nodeBin, _ := exec.LookPath("node")
	bunBin := findBun()
	commit := gitShortSHA(repo)
	stamp := time.Now().UTC().Format(time.RFC3339)

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	header := []string{
		"timestamp", "git_commit", "label",
		"suite", "program", "parity",
		"node_ms", "node_peak_rss_mib",
		"bun_ms", "bun_peak_rss_mib",
		"go_ms", "go_peak_rss_mib", "go_binary_mb",
		"typestrict_min_ms", "typestrict_median_ms", "typestrict_peak_rss_mib",
		"typestrict_alloc_mb", "typestrict_allocs", "typestrict_gcs", "typestrict_binary_mb",
		"ts_vs_go_time_ratio", "ts_vs_node_time_ratio", "ts_vs_bun_time_ratio",
		"ts_vs_go_mem_ratio", "ts_vs_node_mem_ratio", "ts_vs_bun_mem_ratio",
		"notes",
	}
	if err := w.Write(header); err != nil {
		return err
	}
	var allRows [][]string
	var updates []progressUpdate
	buildBase := filepath.Join(root, ".build", "csv")
	limit := 120 * time.Second
	baselinesDirty := false
	fmt.Printf("Benchmarking suites=%s (ts_runs=%d, baselines=1x cached at %s, commit=%s, label=%s) -> %s\n",
		strings.Join(suites, ","), runs, filepath.Base(baselinePath), commit, label, outPath)
	fmt.Printf("%-11s %-22s %8s %7s %8s %7s %8s %7s %8s %7s  %s\n",
		"suite", "program", "node ms", "node MB", "bun ms", "bun MB", "go ms", "go MB", "ts ms", "ts MB", "parity")

	// Collect all target benchmarks and build TypeStrict binaries in parallel BEFORE the
	// serial timing loop so compilation saturates all CPU cores while timing stays uncontended.
	type benchItem struct {
		suite, name, src, dir string
		buildErr              error
	}
	var items []benchItem
	for _, suite := range suites {
		sources, err := filepath.Glob(filepath.Join(root, "bench", suite, "*.ts"))
		if err != nil {
			return err
		}
		slices.Sort(sources)
		for _, src := range sources {
			name := strings.TrimSuffix(filepath.Base(src), ".ts")
			if len(wanted) > 0 && !slices.ContainsFunc(wanted, func(q string) bool { return strings.Contains(name, q) }) {
				continue
			}
			items = append(items, benchItem{
				suite: suite, name: name, src: src,
				dir: filepath.Join(buildBase, suite, name),
			})
		}
	}
	each(len(items), func(i int) {
		_, _, items[i].buildErr = built(root, langc, items[i].src, items[i].dir, nil)
	})

	total, failed := 0, 0
	for _, item := range items {
		suite, name, src, dir := item.suite, item.name, item.src, item.dir
		total++
		var notes []string
		tsOK := true
		var tsRun runStats
		var allocMB, binMB float64
		var allocs, gcs int64
		if item.buildErr != nil {
			tsOK = false
			notes = append(notes, "ts build: "+cut(item.buildErr.Error(), 120))
		} else {
			prog := filepath.Join(dir, "program")
			if info, err := os.Stat(prog); err == nil {
				binMB = float64(info.Size()) / (1024.0 * 1024.0)
			}
			// Warm up newly built Mach-O binary once (clears macOS AMFI/Gatekeeper cold-start tax)
			// and capture heap/GC stats in that same untimed pass.
			warmDir, _ := os.MkdirTemp("", "csvwarm-")
			sr := execute(warmDir, []string{"LANG_STATS=1"}, limit, "", prog)
			_ = os.RemoveAll(warmDir)
			if sr.timedOut {
				tsOK = false
				notes = append(notes, "ts: timed out")
			} else if sr.code != 0 {
				tsOK = false
				notes = append(notes, "ts: "+cut(strings.TrimSpace(sr.stderr), 200))
			} else {
				st := stats(sr.stderr)
				allocs = st["allocs"]
				allocMB = float64(st["bytes"]) / (1024.0 * 1024.0)
				gcs = st["gc"]
				tsRun = sampleRuns(runs, limit, nil, prog)
				if !tsRun.ok {
					tsOK = false
					notes = append(notes, "ts: "+tsRun.problem)
				}
			}
		}

		key := suite + "/" + name
		base, haveCached := baselines[key]
		if !haveCached {
			base = baselineRow{suite: suite, program: name}
		}

		jsPath := strings.TrimSuffix(src, ".ts") + ".js"
		_, jsErr := os.Stat(jsPath)
		hasJS := jsErr == nil
		goSrc := filepath.Join(root, "bench", "goref", suite, name, "main.go")
		_, goErr := os.Stat(goSrc)
		hasGoSrc := goErr == nil

		var nodeRun, bunRun, goRun runStats
		// Execute Node.js ONCE if missing from cache or refresh requested.
		if hasJS && nodeBin != "" && (refreshBaselines || !base.hasNode) {
			nodeRun = sampleRuns(1, limit, nil, nodeBin, jsPath)
			if nodeRun.ok {
				base.hasNode, base.nodeMS, base.nodeMB = true, nodeRun.minMS, nodeRun.peakMB
				baselinesDirty = true
			} else {
				notes = append(notes, "node: "+nodeRun.problem)
			}
		}
		// Execute Bun.js ONCE if missing from cache or refresh requested.
		if hasJS && bunBin != "" && (refreshBaselines || !base.hasBun) {
			bunRun = sampleRuns(1, limit, nil, bunBin, jsPath)
			if bunRun.ok {
				base.hasBun, base.bunMS, base.bunMB = true, bunRun.minMS, bunRun.peakMB
				baselinesDirty = true
			} else {
				notes = append(notes, "bun: "+bunRun.problem)
			}
		}
		// Execute plain optimized Go ONCE if missing from cache or refresh requested.
		if hasGoSrc && (refreshBaselines || !base.hasGo) {
			goDir := filepath.Join(buildBase, "goref", suite, name)
			_ = os.MkdirAll(goDir, 0o755)
			goBin := filepath.Join(goDir, "goref")
			if said, err := command(root, nil, "go", "build", "-o", goBin, goSrc); err != nil {
				notes = append(notes, "go build: "+cut(strings.TrimSpace(said), 120))
			} else {
				var gBinMB float64
				if info, err := os.Stat(goBin); err == nil {
					gBinMB = float64(info.Size()) / (1024.0 * 1024.0)
				}
				// Untimed warm-up clears macOS Gatekeeper verification on the freshly built Go binary
				// so the single recorded measurement reflects actual execution time, not OS signing latency.
				warmDir, _ := os.MkdirTemp("", "csvwarmgo-")
				_ = execute(warmDir, nil, limit, "", goBin)
				_ = os.RemoveAll(warmDir)
				goRun = sampleRuns(1, limit, nil, goBin)
				if goRun.ok {
					base.hasGo, base.goMS, base.goMB, base.goBinMB = true, goRun.minMS, goRun.peakMB, gBinMB
					baselinesDirty = true
				} else {
					notes = append(notes, "go: "+goRun.problem)
				}
			}
		}
		if baselinesDirty {
			baselines[key] = base
		}

		golden := ""
		if data, err := os.ReadFile(strings.TrimSuffix(src, ".ts") + ".out"); err == nil {
			golden = strings.TrimSpace(string(data))
		}
		parity := "ok"
		switch {
		case !tsOK:
			parity = "ts_failed"
			failed++
		case golden != "" && tsRun.stdout != golden:
			parity = "ts_differs_out"
			notes = append(notes, fmt.Sprintf("ts=%q want=%q", cut(tsRun.stdout, 40), cut(golden, 40)))
			failed++
		case hasGoSrc && !base.hasGo:
			parity = "go_failed"
			failed++
		case goRun.ok && tsRun.stdout != goRun.stdout:
			parity = "ts_differs_go"
			notes = append(notes, fmt.Sprintf("ts=%q go=%q", cut(tsRun.stdout, 40), cut(goRun.stdout, 40)))
			failed++
		case nodeRun.ok && tsRun.stdout != nodeRun.stdout:
			parity = "ts_differs_node"
			notes = append(notes, fmt.Sprintf("ts=%q node=%q", cut(tsRun.stdout, 40), cut(nodeRun.stdout, 40)))
			failed++
		case bunRun.ok && tsRun.stdout != bunRun.stdout:
			parity = "ts_differs_bun"
			notes = append(notes, fmt.Sprintf("ts=%q bun=%q", cut(tsRun.stdout, 40), cut(bunRun.stdout, 40)))
			failed++
		case hasJS && nodeBin != "" && !base.hasNode:
			parity = "node_failed"
		case hasJS && bunBin != "" && !base.hasBun:
			parity = "bun_failed"
		case !hasJS && !hasGoSrc:
			parity = "ts_only"
		}

		row := []string{
			stamp, commit, label,
			suite, name, parity,
			fmtFloat(base.hasNode, base.nodeMS, 2),
			fmtFloat(base.hasNode, base.nodeMB, 2),
			fmtFloat(base.hasBun, base.bunMS, 2),
			fmtFloat(base.hasBun, base.bunMB, 2),
			fmtFloat(base.hasGo, base.goMS, 2),
			fmtFloat(base.hasGo, base.goMB, 2),
			fmtFloat(base.hasGo, base.goBinMB, 2),
			fmtFloat(tsOK, tsRun.minMS, 2),
			fmtFloat(tsOK, tsRun.medianMS, 2),
			fmtFloat(tsOK, tsRun.peakMB, 2),
			fmtFloat(tsOK, allocMB, 2),
			func() string {
				if !tsOK {
					return ""
				}
				return strconv.FormatInt(allocs, 10)
			}(),
			func() string {
				if !tsOK {
					return ""
				}
				return strconv.FormatInt(gcs, 10)
			}(),
			fmtFloat(tsOK, binMB, 2),
			fmtRatio(tsOK, base.hasGo, tsRun.minMS, base.goMS),
			fmtRatio(tsOK, base.hasNode, tsRun.minMS, base.nodeMS),
			fmtRatio(tsOK, base.hasBun, tsRun.minMS, base.bunMS),
			fmtRatio(tsOK, base.hasGo, tsRun.peakMB, base.goMB),
			fmtRatio(tsOK, base.hasNode, tsRun.peakMB, base.nodeMB),
			fmtRatio(tsOK, base.hasBun, tsRun.peakMB, base.bunMB),
			strings.Join(notes, "; "),
		}
		if err := w.Write(row); err != nil {
			return err
		}
		w.Flush()
		allRows = append(allRows, row)
		updates = append(updates, progressUpdate{
			suite: suite, program: name, base: base,
			tsOK: tsOK, tsMS: tsRun.minMS, tsMB: tsRun.peakMB, tsAllocMB: allocMB,
		})
		dash := func(ok bool, v float64, width int) string {
			if !ok {
				return fmt.Sprintf("%*s", width, "-")
			}
			return fmt.Sprintf("%*.1f", width, v)
		}
		fmt.Printf("%-11s %-22s %s %s %s %s %s %s %s %s  %s\n",
			suite, cut(name, 22),
			dash(base.hasNode, base.nodeMS, 8), dash(base.hasNode, base.nodeMB, 7),
			dash(base.hasBun, base.bunMS, 8), dash(base.hasBun, base.bunMB, 7),
			dash(base.hasGo, base.goMS, 8), dash(base.hasGo, base.goMB, 7),
			dash(tsOK, tsRun.minMS, 8), dash(tsOK, tsRun.peakMB, 7),
			parity)
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return err
	}
	if baselinesDirty {
		if err := saveBaselines(baselinePath, baselines); err != nil {
			return err
		}
		fmt.Printf("Saved %d one-time baselines to %s\n", len(baselines), baselinePath)
	}
	if len(updates) > 0 {
		if err := updateProgressCSV(progressPath, label, updates); err != nil {
			return err
		}
		fmt.Printf("Updated %d rows (label=%s) in %s\n", len(updates), label, progressPath)
	}
	if recordHistory && len(allRows) > 0 {
		if err := appendHistory(historyPath, header, allRows); err != nil {
			return err
		}
		fmt.Printf("Appended %d rows to history %s\n", len(allRows), historyPath)
	}
	fmt.Printf("\nWrote %d benchmark rows to %s (%d parity/build failures)\n", total, outPath, failed)
	if failed > 0 {
		return fmt.Errorf("%d benchmarks failed parity or build", failed)
	}
	return nil
}
