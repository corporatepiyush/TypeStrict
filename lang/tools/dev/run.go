// The runner: compiles and runs every example and workload and compares what each prints.
package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
)

// runner is one run of the examples.
type runner struct {
	root, build, langc   string
	opts                 []string
	matrix, update, race bool
	network              bool     // also the programs that open a local port
	passed               *passes  // nil when expected output is being written
	env                  []string // for `go build`, besides what this process has
}

// ownCache gives the builds of thousands of programs a cache of their own, and the way to remove
// it: each leaves most of a megabyte in Go's build cache for days.
func (r *runner) ownCache() func() {
	cache := filepath.Join(r.build, "matrix-cache")
	r.env = []string{"GOCACHE=" + cache}
	return func() { os.RemoveAll(cache) }
}

// runExamples runs the examples and workloads, or with --matrix the corpus of thousands.
func runExamples(root string, args []string) error {
	r := runner{root: root, build: filepath.Join(root, ".build"), opts: []string{"none", "all", "refined"}}
	var wanted []string
	chosen, forced := false, false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--matrix":
			r.matrix = true
		case "--update":
			r.update = true
		case "--network":
			r.network = true
		case "--all":
			forced = true
		case "--race":
			r.race = true
		case "--opt":
			if i+1 >= len(args) {
				return fmt.Errorf("--opt requires a comma-separated value")
			}
			r.opts, chosen = strings.Split(args[i+1], ","), true
			i++
		default:
			if strings.HasPrefix(args[i], "-") {
				return fmt.Errorf("unknown flag %q", args[i])
			}
			wanted = append(wanted, args[i])
		}
	}
	if r.matrix && !chosen {
		r.opts = []string{"none", "refined"}
	}
	var err error
	if r.langc, err = compiler(root); err != nil {
		return err
	}
	if !r.update {
		if r.passed, err = loadPasses(root, r.langc, forced); err != nil {
			return err
		}
	}
	if r.matrix {
		defer r.ownCache()()
	}
	programs, rejects, err := r.programs()
	if err != nil {
		return err
	}
	keep := func(path string) bool {
		name := strings.TrimSuffix(filepath.Base(path), ".ts")
		return len(wanted) == 0 || slices.ContainsFunc(wanted, func(w string) bool { return strings.Contains(name, w) })
	}
	programs = slices.DeleteFunc(programs, func(p string) bool { return !keep(p) })
	rejects = slices.DeleteFunc(rejects, func(p string) bool { return !keep(p) })
	var unchanged atomic.Int64
	problems := make([]string, len(programs)+len(rejects))
	each(len(problems), func(i int) {
		skipped := false
		if i < len(programs) {
			problems[i], skipped = r.one(programs[i])
		} else {
			problems[i], skipped = r.refused(rejects[i-len(programs)])
		}
		if skipped {
			unchanged.Add(1)
		}
	})
	if err := r.passed.save(); err != nil {
		return err
	}
	failed := 0
	for i, problem := range problems {
		if problem == "" {
			continue
		}
		failed++
		path := programs
		at := i
		if i >= len(programs) {
			path, at = rejects, i-len(programs)
		}
		fmt.Printf("FAIL %s: %s\n", strings.TrimSuffix(filepath.Base(path[at]), ".ts"), problem)
	}
	fmt.Printf("%d/%d passed at %s; %d of them unchanged since they last passed\n", len(problems)-failed, len(problems), strings.Join(r.opts, ","), unchanged.Load())
	if failed > 0 {
		return fmt.Errorf("%d failed", failed)
	}
	return nil
}

// programs lists what must run and what must be refused.
func (r runner) programs() (programs, rejects []string, err error) {
	if r.matrix {
		top := filepath.Join(r.root, "examples", "matrix")
		err = filepath.WalkDir(top, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".ts") {
				return err
			}
			if rel, _ := filepath.Rel(top, path); strings.HasPrefix(rel, "reject"+string(filepath.Separator)) {
				rejects = append(rejects, path)
			} else {
				programs = append(programs, path)
			}
			return nil
		})
	} else {
		folders := []string{"examples/run", "bench/jetstream", "bench/jetstream3", "bench/structures", "bench/apps", "bench/extended"}
		if r.network {
			folders = append(folders, "examples/network")
		}
		for _, pattern := range folders {
			found, err := filepath.Glob(filepath.Join(r.root, pattern, "*.ts"))
			if err != nil {
				return nil, nil, err
			}
			programs = append(programs, found...)
		}
	}
	slices.SortFunc(programs, func(a, b string) int { return strings.Compare(filepath.Base(a), filepath.Base(b)) })
	slices.Sort(rejects)
	return programs, rejects, err
}
