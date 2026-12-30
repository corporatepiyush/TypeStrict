// How one program is judged. A change here reruns everything that has passed (see passes.go);
// a change to how the runs are chosen or reported does not.
package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// levels names the optimization settings: "all" is stage one alone, "refined" adds stage two.
var levels = map[string]string{"none": "none", "all": "stmt,fuse,loops", "refined": ""}

// measured reports a workload: too big to run without optimization, with its own expected output.
func (r runner) measured(path string) bool {
	return slices.Contains([]string{"jetstream", "jetstream3", "structures", "apps", "extended"}, filepath.Base(filepath.Dir(path))) && strings.Contains(path, string(filepath.Separator)+"bench"+string(filepath.Separator))
}

// one builds and runs a program at each level and says what is wrong with it, if anything, and
// whether it was skipped whole.
func (r runner) one(src string) (problem string, skipped bool) {
	name := strings.TrimSuffix(filepath.Base(src), ".ts")
	outputs := map[string]string{}
	opts := r.opts
	if r.measured(src) {
		opts = []string{"refined"}
	}
	expected, _ := os.ReadFile(strings.TrimSuffix(src, ".ts") + ".out")
	own := sources(src, map[string]bool{})
	var passing []string
	ran := map[string]string{} // Go already built and run, and what it printed: levels often agree
	skipped = true
	for _, opt := range opts {
		key := ""
		if r.passed != nil && own != "" {
			key = stamp("source", r.passed.front, opt, fmt.Sprint(r.race), own, string(expected))
		}
		if r.passed.has(key) { // it gave the expected output then
			outputs[opt] = string(expected)
			continue
		}
		out, built, fresh, problem := r.level(src, name, opt, string(expected), ran)
		if problem != "" {
			return problem, false
		}
		skipped = skipped && !fresh
		outputs[opt] = out
		passing = append(passing, key, built)
	}
	last := outputs[opts[len(opts)-1]]
	for _, opt := range opts {
		if outputs[opt] != last {
			return fmt.Sprintf("optimisation levels disagree: %s gave %q, %s gave %q", opt, cut(outputs[opt], 200), opts[len(opts)-1], cut(last, 200)), false
		}
	}
	out, golden := last, strings.TrimSuffix(src, ".ts")+".out"
	if r.update && !r.measured(src) {
		if err := os.WriteFile(golden, []byte(out), 0o644); err != nil {
			return err.Error(), false
		}
		return "", false
	}
	if want, err := os.ReadFile(golden); err != nil || string(want) != out {
		return fmt.Sprintf("output differs: %q", cut(out, 300)), false
	}
	r.passed.add(passing...) // only now: every level gave what is expected
	return "", skipped
}

// level builds and runs a program with one optimization setting. It does not build Go that has
// passed before: built names that Go, and ran says whether it was built and run now.
func (r runner) level(src, name, opt, expected string, seen map[string]string) (output, built string, ran bool, problem string) {
	c := exec.Command(r.langc, "build", src)
	c.Env = append(os.Environ(), "LANG_ROOT="+r.root, "OPT="+levels[opt])
	var code, notes bytes.Buffer
	c.Stdout, c.Stderr = &code, &notes
	if err := c.Run(); err != nil {
		return "", "", true, fmt.Sprintf("compile (%s): %s", opt, cut(code.String(), 600))
	}
	if strings.Contains(notes.String(), "discarded") {
		return "", "", true, "refine: " + cut(notes.String(), 600)
	}
	if r.passed != nil {
		built = stamp("go", r.passed.back, opt, fmt.Sprint(r.race), code.String(), expected)
		if r.passed.has(built) {
			return expected, built, false, ""
		}
	}
	if out, ok := seen[code.String()]; ok { // the very same Go: the same program
		return out, built, true, ""
	}
	dir := filepath.Join(r.build, opt, name)
	if r.matrix {
		dir = filepath.Join(r.build, "matrix-tmp", filepath.Base(filepath.Dir(src))+"-"+name+"-"+opt)
	}
	// each build is thrown away once it has passed; a failed one is kept to be looked at,
	// except in the corpus, where there are thousands
	defer func() {
		if problem == "" || r.matrix {
			os.RemoveAll(dir)
		}
	}()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", true, err.Error()
	}
	source, program := filepath.Join(dir, "main.go"), filepath.Join(dir, "program")
	if err := os.WriteFile(source, code.Bytes(), 0o644); err != nil {
		return "", "", true, err.Error()
	}
	build := []string{"build", "-ldflags=-s -w"}
	if r.race {
		build = append(build, "-race")
	}
	if out, err := command(r.root, r.env, "go", append(build, "-o", program, source)...); err != nil {
		return "", "", true, fmt.Sprintf("go build (%s): %s", opt, cut(out, 600))
	}
	empty, err := os.MkdirTemp("", "run-")
	if err != nil {
		return "", "", true, err.Error()
	}
	defer os.RemoveAll(empty)
	limit := 30 * time.Second
	if r.measured(src) {
		limit = 120 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	p := exec.CommandContext(ctx, program)
	p.Dir, p.Stdin = empty, strings.NewReader("line one\nline two\n")
	var stdout, stderr bytes.Buffer
	p.Stdout, p.Stderr = &stdout, &stderr
	err = p.Run()
	switch {
	case ctx.Err() != nil:
		return "", "", true, fmt.Sprintf("run (%s): timed out", opt)
	case err != nil:
		return "", "", true, fmt.Sprintf("run (%s): %v %s", opt, err, cut(stderr.String(), 600))
	}
	seen[code.String()] = stdout.String()
	return stdout.String(), built, true, ""
}

// refused checks a program that must not compile, saying what its first line expects.
func (r runner) refused(src string) (problem string, skipped bool) {
	data, err := os.ReadFile(src)
	if err != nil {
		return err.Error(), false
	}
	key := ""
	if own := sources(src, map[string]bool{}); r.passed != nil && own != "" {
		key = stamp("refused", r.passed.front, leak.String(), own)
	}
	if r.passed.has(key) {
		return "", true
	}
	first, _, _ := strings.Cut(string(data), "\n")
	problem = refusal(r.langc, r.root, src, strings.TrimPrefix(first, "// expect: "))
	if problem == "" {
		r.passed.add(key)
	}
	return problem, false
}

// leak is what a message must never show: the checker's codes, Go's spellings, the library's
// own names. A name the program wrote itself, such as `a__b`, is quoted alone and does not count.
var leak = regexp.MustCompile(`\(TS\d{4}\)|\brt\.|\brecord\d+\b|\bfunc\(|\bResultOf<|\bArmValue\b|\b(Some|None|Ok|Err)Case\b|Generator<|\binterface \{|\bconvert\d+__c`)

// refusal says what is wrong with how a program that must be refused is refused, if anything.
func refusal(langc, root, src, want string) string {
	out, err := command(root, []string{"LANG_ROOT=" + root}, langc, "check", src)
	if err == nil {
		return "accepted, but should be refused with: " + want
	}
	for line := range strings.SplitSeq(out, "\n") {
		if _, said, ok := strings.Cut(line, " error: "); ok && leak.MatchString(said) {
			return "the message shows an internal name: " + cut(said, 200)
		}
	}
	if first, _, _ := strings.Cut(out, "\n"); !strings.Contains(first, want) {
		return fmt.Sprintf("wants: %s; says: %s", want, cut(out, 200))
	}
	return ""
}
