package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
)

// The integers and forms are written twice, for the compiler's checker and for plain `tsc`: a
// name or a method added to one and not the other would be refused in an editor, or accepted
// only there.
func TestEditorTypesKeepUp(t *testing.T) {
	read := func(files ...string) string {
		var all []byte
		for _, f := range files {
			text, err := os.ReadFile(filepath.Join("..", "prelude", f))
			if err != nil {
				t.Fatal(err)
			}
			all = append(append(all, text...), '\n')
		}
		return string(all)
	}
	compiler := read("compiler.d.ts")
	// plain tsc is given every other file of the prelude, and editor/ in place of compiler.d.ts
	shared, err := filepath.Glob(filepath.Join("..", "prelude", "*.d.ts"))
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	mine, err := filepath.Glob(filepath.Join("..", "prelude", "editor", "*.d.ts"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range mine {
		files = append(files, "editor/"+filepath.Base(f))
	}
	for _, f := range shared {
		if filepath.Base(f) != "compiler.d.ts" {
			files = append(files, filepath.Base(f))
		}
	}
	editor := read(files...)
	// found gives the names a pattern captures, without the compiler's own `__` forms
	found := func(text, pattern string) (names []string) {
		for _, m := range regexp.MustCompile(pattern).FindAllStringSubmatch(text, -1) {
			if len(m[1]) < 2 || m[1][:2] != "__" {
				names = append(names, m[1])
			}
		}
		slices.Sort(names)
		return slices.Compact(names)
	}
	const declared = `(?m)^(?:declare )?(?:function|type|interface|const) (\w+)`
	for _, name := range found(compiler, declared) {
		// `Integer` and `Converted` are declared in both; the rest must be too
		if !slices.Contains(found(editor, declared), name) {
			t.Errorf("compiler.d.ts declares %s, which plain tsc is not told of", name)
		}
	}
	const method = `(?m)(?:^  |; )(\w+)(?:<[^()]*>)?\(` // several may share a line
	for _, name := range found(compiler, method) {
		if !slices.Contains(found(editor, method), name) {
			t.Errorf("an integer has .%s for the compiler and not for plain tsc", name)
		}
	}
}
