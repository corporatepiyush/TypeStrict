// A record that holds itself, `{ next: Option<N> }`, is as good a type as any other; Go has no
// struct of endless size, so such a record is held behind a pointer. Nothing in the language
// can tell: values never change.
package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strings"
)

// box is the name of the struct behind a record that is held by pointer.
const box = "__box"

// boxRecords finds the records that reach themselves without a list, dictionary, union or
// function in between, each of which is a reference already.
func (r *registry) boxRecords() {
	var reaches func(t *Type, goal string, seen map[string]bool) bool
	reaches = func(t *Type, goal string, seen map[string]bool) bool {
		if t == nil {
			return false
		}
		switch t.K {
		case tOption, tResult:
			return slices.ContainsFunc(t.Args, func(a *Type) bool { return reaches(a, goal, seen) })
		case tRecord:
			if t.Name == goal {
				return true
			}
			// C16.5: generic records like `Box<Tree>` may carry `goal` inside `t.Args`.
			if slices.ContainsFunc(t.Args, func(a *Type) bool { return reaches(a, goal, seen) }) {
				return true
			}
			rec := r.records[t.Name]
			if rec == nil || seen[t.Name] {
				return false
			}
			seen[t.Name] = true
			return slices.ContainsFunc(rec.fields, func(f field) bool { return reaches(f.typ, goal, seen) })
		}
		return false
	}
	for name, rec := range r.records {
		if slices.ContainsFunc(rec.fields, func(f field) bool { return reaches(f.typ, name, map[string]bool{}) }) {
			r.boxed[name] = true
		}
	}
}

// addressed writes every literal of a boxed record as the address of its struct.
func addressed(source string, boxed map[string]bool) string {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "main.go", source, parser.SkipObjectResolution)
	if err != nil {
		return source // the check that follows says what is wrong with it
	}
	type edit struct {
		at   int
		text string
	}
	var edits []edit
	offset := func(p token.Pos) int { return fset.Position(p).Offset }
	ast.Inspect(file, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		named := lit.Type
		switch t := named.(type) {
		case *ast.IndexExpr:
			named = t.X
		case *ast.IndexListExpr:
			named = t.X
		}
		if id, ok := named.(*ast.Ident); ok && boxed[id.Name] {
			// in brackets, since `&T{}.f` would take the address of the field
			edits = append(edits, edit{offset(lit.Pos()), "(&"}, edit{offset(id.End()), box}, edit{offset(lit.End()), ")"})
		}
		return true
	})
	slices.SortStableFunc(edits, func(a, b edit) int { return a.at - b.at })
	var b strings.Builder
	last := 0
	for _, e := range edits {
		b.WriteString(source[last:e.at])
		b.WriteString(e.text)
		last = e.at
	}
	b.WriteString(source[last:])
	return b.String()
}
