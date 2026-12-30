// The facts in the written Go, read back as another program would: by the syntax tree alone.
package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

// TestAnnotate checks that a directive lands above its declaration and nothing else moves.
func TestAnnotate(t *testing.T) {
	code := "package main\n\nfunc f() {}\n\ntype T struct{}\n\nfunc compare__T(a, b T) int { return 0 }\n"
	out := annotate([]byte(code), facts{whole: []string{"contract 1"}, names: map[string][]string{"f": {"from 3", "pure"}}}, nil)
	// a function of the program says where it was written; what follows it does not inherit that
	placedAt := string(annotate([]byte(code), facts{}, map[string]string{"f": "lib/a.ts:3"}))
	if !strings.Contains(placedAt, "//line @/3/lib/a.ts:1\nfunc f()") || !strings.Contains(placedAt, "//line go:1\nfunc compare__T") {
		t.Fatalf("line directives: %q", placedAt)
	}
	tree, err := parser.ParseFile(token.NewFileSet(), "out.go", out, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	said := map[string]string{}
	for _, d := range tree.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Doc != nil {
			for _, c := range fn.Doc.List {
				said[fn.Name.Name] += c.Text + ";"
			}
		}
	}
	if said["f"] != "//ts:from 3;//ts:pure;" || !strings.HasPrefix(said["compare__T"], "//ts:made order") {
		t.Fatalf("directives: %q", said)
	}
	if !strings.HasPrefix(string(out), "//ts:contract 1\n\npackage main") {
		t.Fatalf("header: %q", out[:40])
	}
}
