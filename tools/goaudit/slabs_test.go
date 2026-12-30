package main

import (
	"bytes"
	"go/ast"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Each example of `testdata/slabs.go` is proposed as its comment says, or not at all.
func TestSlabs(t *testing.T) {
	path, _ := filepath.Abs("testdata/slabs.go")
	units, _, _, err := load("../../lang", []string{path}, true)
	if err != nil || len(units) != 1 {
		t.Fatal("did not load", err)
	}
	var out bytes.Buffer
	slabs(units, nil, &out)
	for _, d := range units[0].files[0].Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Doc == nil {
			continue
		}
		want, ok := strings.CutPrefix(strings.TrimSpace(fn.Doc.Text()), "slab: ")
		if !ok {
			continue
		}
		got := "none"
		from, to := units[0].fset.PositionFor(fn.Pos(), false).Line, units[0].fset.PositionFor(fn.End(), false).Line
		for line := range strings.Lines(out.String()) {
			if strings.Contains(line, ": "+fn.Name.Name+": ") {
				got = "loop"
				if strings.Contains(line, "in one block") {
					got = "together"
				}
			}
			// what is found along calls is said by the line of the loop
			if _, rest, ok := strings.Cut(line, "slabs.go:"); ok && strings.Contains(line, "through calls") {
				at, _ := strconv.Atoi(rest[:strings.IndexByte(rest, ':')])
				if at >= from && at <= to {
					got = "calls"
					if !strings.Contains(line, "up to 3 ") {
						t.Errorf("%s: the heaviest way makes three: %s", fn.Name.Name, line)
					}
				}
			}
		}
		if got != want {
			t.Errorf("%s: proposed %q, want %q\n%s", fn.Name.Name, got, want, out.String())
		}
	}
}
