package main

import (
	"go/ast"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

type reported struct {
	id   string
	line int
}

// collect runs the checks as the program does, on several goroutines printing to one file.
func collect(t *testing.T, units []*unit) (out []reported) {
	file, err := os.Create(filepath.Join(t.TempDir(), "found"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	total := 0
	for _, n := range audit(units, []string{"cases"}, maxWorkers, "", file) {
		total += n
	}
	text, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`(?m)^cases:(\d+): \[([\w-]+)\]`).FindAllStringSubmatch(string(text), -1) {
		line, _ := strconv.Atoi(m[1])
		out = append(out, reported{m[2], line})
	}
	if total != len(out) {
		t.Errorf("%d findings were printed and %d counted", len(out), total)
	}
	return out
}

// Every check has an example and fires inside it: a check that cannot fire is not a check.
// Those that read paths, or record a known mistake, must also stay silent on the correct
// code written beside it.
func TestChecks(t *testing.T) {
	wanted, silent := map[string]bool{}, map[string]bool{}
	for _, name := range []string{"testdata/cases.go", "testdata/flows.go", "testdata/data.go", "testdata/fromfixes.go", "testdata/compiler.go", "testdata/taint.go", "testdata/practices.go", "testdata/codegraph.go", "testdata/lessons_typestrict.go"} {
		path, _ := filepath.Abs(name)
		units, _, _, err := load("../../lang", []string{path}, true)
		if err != nil || len(units) != 1 {
			t.Fatal(name, "did not load", err)
		}
		u := units[0]
		found := collect(t, units)
		for _, d := range u.files[0].Decls {
			var doc *ast.CommentGroup
			switch x := d.(type) {
			case *ast.FuncDecl:
				doc = x.Doc
			case *ast.GenDecl:
				doc = x.Doc
			}
			if doc == nil {
				continue
			}
			kind, list, ok := strings.Cut(strings.TrimSpace(doc.Text()), ": ")
			if !ok || kind != "want" && kind != "silent" {
				continue
			}
			from, to := u.fset.PositionFor(d.Pos(), false).Line, u.fset.PositionFor(d.End(), false).Line
			for id := range strings.FieldsSeq(list) {
				fired := 0
				for _, f := range found {
					if f.id == id && f.line >= from && f.line <= to {
						fired = f.line
					}
				}
				switch {
				case kind == "want":
					wanted[id] = true
					if fired == 0 {
						t.Errorf("%s did not fire in %s lines %d-%d", id, name, from, to)
					}
				default:
					silent[id] = true
					if fired != 0 {
						t.Errorf("%s fired on correct code at %s:%d", id, name, fired)
					}
				}
			}
		}
	}
	seen := map[string]bool{}
	for _, c := range checks {
		if seen[c.id] {
			t.Errorf("two checks are called %s", c.id)
		}
		seen[c.id] = true
		if !wanted[c.id] {
			t.Errorf("%s has no example", c.id)
		}
		if (c.group == "bug" || c.group == "path" || c.group == "data" || c.group == "fix" || c.group == "compiler") && !silent[c.id] {
			t.Errorf("%s has no correct example to stay silent on", c.id)
		}
	}
	for id := range wanted {
		if !seen[id] {
			t.Errorf("an example names %s, which is no check", id)
		}
	}
	t.Logf("%d checks, %d also shown silent on correct code", len(checks), len(silent))
}
