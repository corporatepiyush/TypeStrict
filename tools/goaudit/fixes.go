// Scoring checks against real fixes. Each case holds a package as it was before a commit and
// after it; a check catches the fix if it reports more in the changed files before than after.
// That is the test a check has to pass to be worth keeping: somebody once had to fix this.
//
//	cases/<name>/before/*.go  cases/<name>/after/*.go  cases/<name>/changed (file names)
//
// The code is only parsed and type-checked, never built or run. Imports outside the standard
// library are left unresolved and the checker carries on without their types.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// library is the standard library, loaded whole before anything runs side by side, so that
// looking a package up afterwards only reads.
type library map[string]*types.Package

func (l library) Import(path string) (*types.Package, error) {
	if p, ok := l[path]; ok {
		return p, nil
	}
	return nil, fmt.Errorf("%s is not in the standard library", path)
}

func loadLibrary(dir string) (library, error) {
	cmd := exec.Command("go", "list", "-e", "-export", "-deps", "-json=ImportPath,Export", "std")
	// only the toolchain already here, and nothing fetched
	cmd.Dir, cmd.Env = dir, append(os.Environ(), "GOTOOLCHAIN=local", "GOPROXY=off", "GOFLAGS=")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	exports := map[string]string{}
	for d := json.NewDecoder(bytes.NewReader(out)); d.More(); {
		var p struct{ ImportPath, Export string }
		if err := d.Decode(&p); err != nil {
			return nil, err
		}
		if p.Export != "" {
			exports[p.ImportPath] = p.Export
		}
	}
	base := importer.ForCompiler(token.NewFileSet(), "gc", func(path string) (io.ReadCloser, error) { return os.Open(exports[path]) })
	l := library{}
	for path := range exports {
		if p, err := base.Import(path); err == nil {
			l[path] = p
		}
	}
	return l, nil
}

// lenient reads the package in a directory without building it: what will not resolve is left
// untyped. only, when not empty, says which files make the package's name.
func lenient(dir string, only []string, std library) (u *unit, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("%s: %v", dir, p)
		}
	}()
	paths, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	fset := token.NewFileSet()
	var files []*ast.File
	name := ""
	for _, path := range paths {
		if len(only) == 0 && strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution|parser.ParseComments)
		if err != nil {
			continue
		}
		if name == "" && (len(only) == 0 || slices.Contains(only, filepath.Base(path))) {
			name = f.Name.Name
		}
		files = append(files, f)
	}
	files = slices.DeleteFunc(files, func(f *ast.File) bool { return f.Name.Name != name })
	if len(files) == 0 {
		return nil, fmt.Errorf("%s: nothing to read", dir)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Implicits: map[ast.Node]types.Object{},
	}
	conf := types.Config{Importer: std, Error: func(error) {}} // carry on past what cannot resolve
	pkg, _ := conf.Check(name, fset, files, info)
	u = newUnit(fset, files, info, pkg)
	u.prepare()
	return u, nil
}

// side reads one version of a package and counts, for each check, what it says about the
// changed files. A check that fails on code it does not understand says nothing.
func side(dir string, changed []string, std library) (found map[string][]int, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("%s: %v", dir, p)
		}
	}()
	u, err := lenient(dir, changed, std)
	if err != nil {
		return nil, err
	}
	found = map[string][]int{}
	x := indexed()
	for _, file := range u.files {
		base := filepath.Base(u.fset.PositionFor(file.Pos(), false).Filename)
		if !slices.Contains(changed, base) {
			continue
		}
		for _, d := range file.Decls {
			inspect(task{u, base, d}, x, func(f finding) { found[f.check.id] = append(found[f.check.id], f.line) })
		}
	}
	return found, nil
}

// look prints what the chosen checks say about each directory, read leniently.
func look(dirs []string, wanted []string, workers int, out io.Writer) error {
	here, err := os.Getwd()
	if err != nil {
		return err
	}
	std, err := loadLibrary(here)
	if err != nil {
		return err
	}
	x := indexed()
	var outMu sync.Mutex
	var running sync.WaitGroup
	for worker := range workers {
		running.Go(func() {
			var local bytes.Buffer
			for i := worker; i < len(dirs); i += workers {
				func() {
					defer func() {
						if p := recover(); p != nil {
							fmt.Fprintln(os.Stderr, "goaudit:", dirs[i], p)
						}
					}()
					u, err := lenient(dirs[i], nil, std)
					if err != nil {
						return
					}
					local.Reset()
					for _, file := range u.files {
						path := u.fset.PositionFor(file.Pos(), false).Filename
						for _, d := range file.Decls {
							inspect(task{u, path, d}, x, func(f finding) {
								if slices.Contains(wanted, f.check.id) {
									fmt.Fprintf(&local, "%s:%d: [%s]\n", f.file, f.line, f.check.id)
								}
							})
						}
					}
					if local.Len() > 0 {
						outMu.Lock()
						_, _ = out.Write(local.Bytes())
						outMu.Unlock()
					}
				}()
			}
		})
	}
	running.Wait()
	return nil
}

// score runs every case and reports, for each check, the fixes it catches. Each goroutine
// takes its share of the cases and keeps its own results until all are done.
func score(dir string, workers int, out io.Writer) error {
	std, err := loadLibrary(dir)
	if err != nil {
		return err
	}
	cases, _ := filepath.Glob(filepath.Join(dir, "cases", "*"))
	type result struct {
		caught, introduced, firing []string
		failed                     error
	}
	results := make([]result, len(cases))
	var running sync.WaitGroup
	for worker := range workers {
		running.Go(func() {
			for i := worker; i < len(cases); i += workers {
				list, err := os.ReadFile(filepath.Join(cases[i], "changed"))
				if err != nil {
					results[i].failed = err
					continue
				}
				changed := strings.Fields(string(list))
				before, err := side(filepath.Join(cases[i], "before"), changed, std)
				if err != nil {
					results[i].failed = err
					continue
				}
				after, err := side(filepath.Join(cases[i], "after"), changed, std)
				if err != nil {
					results[i].failed = err
					continue
				}
				r := &results[i]
				for id, lines := range before {
					if len(lines) > len(after[id]) {
						r.caught = append(r.caught, id)
					}
				}
				for id, lines := range after {
					r.firing = append(r.firing, id)
					if len(lines) > len(before[id]) {
						r.introduced = append(r.introduced, id)
					}
				}
			}
		})
	}
	running.Wait()
	caught, introduced, firing := map[string][]string{}, map[string]int{}, map[string]int{}
	failed := 0
	for i, r := range results {
		if r.failed != nil {
			failed++
			fmt.Fprintln(os.Stderr, "goaudit:", r.failed)
			continue
		}
		for _, id := range r.caught {
			caught[id] = append(caught[id], filepath.Base(cases[i]))
		}
		for _, id := range r.introduced {
			introduced[id]++
		}
		for _, id := range r.firing {
			firing[id]++
		}
	}
	fmt.Fprintf(out, "cases %d, unreadable %d\n", len(cases), failed)
	fmt.Fprintf(out, "%-30s %6s %10s %14s  %s\n", "check", "caught", "introduced", "fires in after", "cases caught")
	for _, c := range checks {
		if len(caught[c.id]) > 0 || firing[c.id] > 0 {
			fmt.Fprintf(out, "%-30s %6d %10d %14d  %s\n", c.id, len(caught[c.id]), introduced[c.id], firing[c.id], strings.Join(caught[c.id], " "))
		}
	}
	return nil
}
