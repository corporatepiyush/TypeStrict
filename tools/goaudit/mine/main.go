// Command mine reads fix and performance commits from cloned repositories. It reads data only:
// nothing in them is built or run.
//
// Usage, from tools/goaudit:
//
//	go run ./mine tag REPOS records.jsonl              tag each small Go change with the fixes it makes
//	go run ./mine extract REPOS records.jsonl OUT N    write N per kind, as they were before and after
//
// REPOS is a folder of git clones; records.jsonl is written by `tag` and read by `extract`;
// OUT is scored by `go run . -fixes OUT`. Exit status: 0 done, 1 an error.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// record is one tagged commit.
type record struct {
	Repo    string   `json:"repo"`
	SHA     string   `json:"sha"`
	Subject string   `json:"subject"`
	Body    string   `json:"body"`
	Files   []string `json:"files"`
	Kinds   []string `json:"kinds"`
	Diff    string   `json:"diff"`
}

// Commits worth reading by their subject, and those that are not about code.
var (
	fixing = regexp.MustCompile(`(?i)\b(fix(es|ed)?|leak|race|deadlock|panic|nil|crash|hang|block(ed|ing)?|goroutine|` +
		`alloc(ation)?s?|avoid|reduce|perf(ormance)?|optimi[sz]e|speed ?up|faster|escape|copy|` +
		`data race|use.after|double|unlock|close)\b`)
	skipped = regexp.MustCompile(`(?i)\b(typo|comment|doc|docs|readme|lint|vet|rename|cleanup|refactor|bump|upgrade|vendor|test|flak)`)
)

// kind recognises one sort of fix: an added line must match need; a removed line must match
// removed, when given; no removed line may match absent, when given.
type kind struct {
	name                  string
	need, removed, absent *regexp.Regexp
}

// kindOf compiles a kind's patterns; an empty one is not asked for.
func kindOf(name, need, removed, absent string) kind {
	compile := func(p string) *regexp.Regexp {
		if p == "" {
			return nil
		}
		return regexp.MustCompile(p)
	}
	return kind{name, compile(need), compile(removed), compile(absent)}
}

// kinds are the fixes looked for.
var kinds = []kind{
	kindOf("defer-unlock", `defer [\w.\[\]]+\.R?Unlock\(\)`, `\.R?Unlock\(\)`, `defer .*Unlock`),
	kindOf("add-unlock", `^\s*[\w.\[\]]+\.R?Unlock\(\)`, ``, `\.R?Unlock\(\)`),
	kindOf("add-lock", `\.R?Lock\(\)`, ``, `\.R?Lock\(\)`),
	kindOf("add-close", `\.Close\(\)`, ``, `\.Close\(\)`),
	kindOf("add-cancel", `defer \w*[cC]ancel\w*\(\)`, ``, `[cC]ancel\w*\(\)`),
	kindOf("add-stop", `\.Stop\(\)`, ``, `\.Stop\(\)`),
	kindOf("timer-for-after", `time\.NewTimer`, `time\.After\(`, ``),
	kindOf("buffer-channel", `make\(chan [^,()]+(\([^)]*\))?, *\w+\)`, `make\(chan [^,()]+(\{\})?\)`, ``),
	kindOf("select-on-done", `case <-[\w.]*(Done\(\)|done|stop\w*|quit\w*|closed?\w*)`, ``, `case <-[\w.]*(Done\(\)|done|stop|quit)`),
	kindOf("nil-check", `if .*[\w\)\]] *[!=]= nil\b`, ``, `[!=]= nil\b`),
	kindOf("len-check", `if .*len\([\w.]+\) *(==|!=|<|<=|>|>=) *\w+`, ``, `len\(`),
	kindOf("assert-ok", `\w+, *(ok\w*) *:?= *[\w.\[\]()]+\.\([\w.*\[\]]+\)`, `\.\([\w.*\[\]]+\)`, `, *ok\w* *:?=`),
	kindOf("map-ok", `\w+, *ok *:?= *[\w.]+\[[^\]]+\]$`, `[\w.]+\[[^\]]+\]`, `, *ok *:?=`),
	kindOf("copy-slice", `slices\.Clone\(|append\(\[\][\w.*]+(\(nil\)|\{\})|append\([\w.]+\[:0:0\]|bytes\.Clone\(`, ``, `slices\.Clone|append\(\[\]|bytes\.Clone`),
	kindOf("copy-map", `maps\.Clone\(`, ``, `maps\.Clone\(`),
	kindOf("zero-removed-slot", `\w[\w.]*\[[^\]]*\] *= *nil\b|clear\(\w[\w.]*\[`, ``, `\] *= *nil`),
	kindOf("preallocate", `make\(\[\][^,()]+, *0, *[\w.()\[\]+*]+\)|\.Grow\(|make\(map\[[^\]]+\][\w.*\[\]{}]+, *[\w.()]+\)|slices\.Grow`, `var \w+ \[\]|:?= *\[\][\w.*]+\{\}|make\(map\[[^\]]+\][\w.*\[\]{}]+\)|strings\.Builder|make\(\[\]`, ``),
	kindOf("strconv-for-fmt", `strconv\.\w+`, `fmt\.Sprint`, ``),
	kindOf("concat-for-sprintf", `"[^"]*" *\+|\+ *"`, `fmt\.Sprintf\("[^"]*%[sv]`, ``),
	kindOf("append-format", `strconv\.Append|fmt\.Appendf|AppendFormat|utf8\.AppendRune|\.AppendText|\.AppendBinary`, `Sprint|\.String\(\)|Format\(|strconv\.`, ``),
	kindOf("sync-pool", `sync\.Pool|[pP]ool\.Get\(\)`, ``, `sync\.Pool|[pP]ool\.Get`),
	kindOf("string-builder", `strings\.Builder|bytes\.Buffer`, `\+= *`, ``),
	kindOf("wrap-error", `%w`, `%v|%s`, `%w`),
	kindOf("errors-is", `errors\.(Is|As)\(`, `[!=]= *[\w.]*Err\w*|\.\(\*?[\w.]*Error\)`, `errors\.(Is|As)`),
	kindOf("waitgroup-add", `\.Add\(\d+\)`, `\.Add\(\d+\)`, ``),
	kindOf("recover-added", `recover\(\)`, ``, `recover\(\)`),
	kindOf("atomic-added", `atomic\.\w+`, ``, `atomic\.`),
	kindOf("once-added", `sync\.Once|\.Do\(func`, ``, `sync\.Once|\.Do\(func`),
	kindOf("err-returned", `if err :?!?=|return .*\berr\b`, `_ *=|^\s*[\w.]+\.(Close|Flush|Write|Sync|Commit)\(`, ``),
	kindOf("loop-var-copy", `^\s*(\w+) := (\w+)$`, ``, ``),
	kindOf("string-bytes-nocopy", `unsafe\.(String|Slice)\b`, `string\(|\[\]byte\(`, ``),
}

// tag names the fixes a change makes.
func tag(added, removed []string) []string {
	var out []string
	for _, k := range kinds {
		needed := slices.ContainsFunc(added, func(a string) bool {
			if k.name == "loop-var-copy" { // the same name on both sides
				m := k.need.FindStringSubmatch(a)
				return m != nil && m[1] == m[2]
			}
			return k.need.MatchString(a)
		})
		switch {
		case !needed,
			k.removed != nil && !slices.ContainsFunc(removed, k.removed.MatchString),
			k.absent != nil && slices.ContainsFunc(removed, k.absent.MatchString):
			continue
		}
		out = append(out, k.name)
	}
	return out
}

// git reads from a repository; nothing in it is run.
func git(repo string, args ...string) []byte {
	out, _ := exec.Command("git", append([]string{"-C", repo}, args...)...).Output()
	return out
}

// source reports a Go file that is the program's own.
func source(name string) bool {
	return strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") && !strings.Contains(name, "vendor/") &&
		!strings.Contains(name, "/testdata/") && !strings.Contains(name, ".pb.")
}

// tagAll reads every repository under root in parallel and streams the tagged commits to out.
func tagAll(root, out string) error {
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	var repoNames []string
	for _, e := range entries {
		repo := filepath.Join(root, e.Name())
		if info, err := os.Stat(filepath.Join(repo, ".git")); err == nil && info.IsDir() {
			repoNames = append(repoNames, e.Name())
		}
	}
	outFile, err := os.Create(out)
	if err != nil {
		return err
	}
	bw := bufio.NewWriterSize(outFile, 64<<10)
	var mu sync.Mutex
	var writeErr error
	taggedTotal := 0
	count, repos := map[string]int{}, map[string]map[string]bool{}

	slots := make(chan struct{}, min(max(1, runtime.GOMAXPROCS(0)), 8))
	var wg sync.WaitGroup
	for _, repoName := range repoNames {
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			repo := filepath.Join(root, repoName)
			logBytes := git(repo, "log", "--no-merges", "--format=%x01%H%x02%s%x02%b%x02", "--numstat")
			log := string(logBytes)
			looked := 0
			var localLines [][]byte
			localCount := map[string]int{}
			first := true
			for entry := range strings.SplitSeq(log, "\x01") {
				if first {
					first = false
					continue
				}
				parts := strings.SplitN(entry, "\x02", 4)
				if len(parts) < 4 {
					continue
				}
				sha, subject, body := parts[0], parts[1], parts[2]
				if !fixing.MatchString(subject) || skipped.MatchString(subject) {
					continue
				}
				var files []string
				total := 0
				for l := range strings.SplitSeq(strings.TrimSpace(parts[3]), "\n") {
					f := strings.Split(l, "\t")
					if len(f) != 3 || !source(f[2]) {
						continue
					}
					added, err1 := strconv.Atoi(f[0])
					gone, err2 := strconv.Atoi(f[1])
					if err1 == nil && err2 == nil {
						files, total = append(files, f[2]), total+added+gone
					}
				}
				if len(files) == 0 || len(files) > 3 || total > 60 {
					continue
				}
				looked++
				diff := string(git(repo, append([]string{"show", "--format=", "--unified=3", "--no-textconv", "--no-ext-diff", sha, "--"}, files...)...))
				var added, removed, code []string
				for l := range strings.SplitSeq(diff, "\n") {
					switch {
					case strings.HasPrefix(l, "+") && !strings.HasPrefix(l, "+++"):
						added = append(added, l[1:])
					case strings.HasPrefix(l, "-") && !strings.HasPrefix(l, "---"):
						removed = append(removed, l[1:])
					}
				}
				for _, l := range added {
					if t := strings.TrimSpace(l); t != "" && !strings.HasPrefix(t, "//") {
						code = append(code, l)
					}
				}
				found := tag(code, removed)
				if len(code) == 0 || len(found) == 0 {
					continue
				}
				data, err := json.Marshal(record{repoName, sha, subject, body[:min(len(body), 400)], files, found, diff[:min(len(diff), 6000)]})
				if err != nil {
					mu.Lock()
					if writeErr == nil {
						writeErr = err
					}
					mu.Unlock()
					return
				}
				localLines = append(localLines, data)
				for _, k := range found {
					localCount[k]++
				}
			}
			mu.Lock()
			defer mu.Unlock()
			fmt.Println(repoName, "fix commits looked at:", looked)
			for _, line := range localLines {
				if writeErr == nil {
					if _, err := bw.Write(line); err != nil {
						writeErr = err
					} else if err := bw.WriteByte('\n'); err != nil {
						writeErr = err
					}
				}
				taggedTotal++
			}
			for k, n := range localCount {
				count[k] += n
				if repos[k] == nil {
					repos[k] = map[string]bool{}
				}
				repos[k][repoName] = true
			}
		})
	}
	wg.Wait()
	flushErr := bw.Flush()
	closeErr := outFile.Close()
	if writeErr != nil {
		return writeErr
	}
	if flushErr != nil {
		return flushErr
	}
	if closeErr != nil {
		return closeErr
	}
	fmt.Println("tagged commits:", taggedTotal)
	names := make([]string, 0, len(count))
	for k := range count {
		names = append(names, k)
	}
	slices.SortFunc(names, func(a, b string) int {
		if count[a] != count[b] {
			return count[b] - count[a]
		}
		return strings.Compare(a, b)
	})
	for _, k := range names {
		fmt.Printf("%5d in %d repos  %s\n", count[k], len(repos[k]), k)
	}
	return nil
}

// extract writes each chosen fix's package as it was before and after.
func extract(root, records, out string, perKind int) error {
	data, err := os.ReadFile(records)
	if err != nil {
		return err
	}
	var rows []record
	for l := range bytes.SplitSeq(data, []byte("\n")) {
		if len(l) == 0 {
			continue
		}
		var r record
		if err := json.Unmarshal(l, &r); err != nil {
			return err
		}
		rows = append(rows, r)
	}
	rand.New(rand.NewPCG(7, 7)).Shuffle(len(rows), func(i, j int) { rows[i], rows[j] = rows[j], rows[i] })
	taken := map[string]int{}
	var chosen []record
	for _, r := range rows {
		folders := map[string]bool{}
		for _, f := range r.Files {
			folders[path.Dir(f)] = true
		}
		if len(folders) != 1 || !slices.ContainsFunc(r.Kinds, func(k string) bool { return taken[k] < perKind }) {
			continue
		}
		for _, k := range r.Kinds {
			taken[k]++
		}
		chosen = append(chosen, r)
	}
	written := 0
	for _, r := range chosen {
		repo, folder := filepath.Join(root, filepath.Base(r.Repo)), path.Dir(r.Files[0])
		if folder == "." {
			folder = ""
		}
		into := filepath.Join(out, "cases", filepath.Base(r.Repo)+"-"+r.SHA[:min(len(r.SHA), 10)])
		complete := true
		for _, side := range [][2]string{{"before", r.SHA + "^"}, {"after", r.SHA}} {
			var names []string
			for n := range strings.SplitSeq(string(git(repo, "ls-tree", "--name-only", side[1]+":"+folder)), "\n") {
				if strings.HasSuffix(n, ".go") && !strings.HasSuffix(n, "_test.go") && !strings.Contains(n, "/") && !strings.HasPrefix(n, ".") && !strings.HasPrefix(n, "-") {
					names = append(names, n)
				}
			}
			if len(names) == 0 || len(names) > 120 {
				complete = false
				break
			}
			if err := os.MkdirAll(filepath.Join(into, side[0]), 0o755); err != nil {
				return err
			}
			for _, n := range names {
				if err := os.WriteFile(filepath.Join(into, side[0], n), git(repo, "show", side[1]+":"+path.Join(folder, n)), 0o644); err != nil {
					return err
				}
			}
		}
		if !complete {
			continue
		}
		changed := make([]string, len(r.Files))
		for i, f := range r.Files {
			changed[i] = path.Base(f)
		}
		for name, text := range map[string]string{"changed": strings.Join(changed, "\n"), "kinds": strings.Join(r.Kinds, "\n"), "subject": r.Subject} {
			if err := os.WriteFile(filepath.Join(into, name), []byte(text), 0o644); err != nil {
				return err
			}
		}
		written++
	}
	fmt.Println("chosen", len(chosen), "written", written)
	return nil
}

// main runs one of the two steps.
func main() {
	var err error
	switch args := os.Args[1:]; {
	case len(args) == 3 && args[0] == "tag":
		err = tagAll(args[1], args[2])
	case len(args) == 5 && args[0] == "extract":
		var n int
		if n, err = strconv.Atoi(args[4]); err == nil {
			err = extract(args[1], args[2], args[3], n)
		}
	default:
		err = fmt.Errorf("usage: mine tag REPOS records.jsonl | mine extract REPOS records.jsonl OUT per-kind")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
