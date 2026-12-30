// The libraries that are imported by name: `import { today } from "std/time"`. They are
// declared in the prelude as modules, and written in Go like the rest of it.
package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
)

const library_ = "std/"

var moduleDeclaration = regexp.MustCompile(`(?m)^declare module "(std/\w+)" \{((?:\n(?:  .*)?)*)\n\}`)
var libraryMember = regexp.MustCompile(`(?m)^  (?:function|const|interface|type) (\w+)`)

// libraryNames maps each name a library gives to the library.
var libraryNames = sync.OnceValue(func() map[string]string {
	out := map[string]string{}
	root := os.Getenv("LANG_ROOT")
	if root == "" {
		root = "."
	}
	files, _ := filepath.Glob(filepath.Join(root, "prelude", "*.d.ts"))
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		for _, m := range moduleDeclaration.FindAllStringSubmatch(string(src), -1) {
			for _, name := range libraryMember.FindAllStringSubmatch(m[2], -1) {
				out[name[1]] = m[1]
			}
		}
	}
	return out
})

// libraryList names the importable libraries for the unknown-import message.
func libraryList() string {
	var out []string
	for _, m := range libraryNames() {
		if !slices.Contains(out, m) {
			out = append(out, m)
		}
	}
	slices.Sort(out)
	return strings.Join(out, ", ")
}

// fromLibrary reports an import of a library rather than of a file of the program.
func fromLibrary(statement *node) bool {
	return statement.kind == kImportDecl && strings.HasPrefix(statement.kids[len(statement.kids)-1].text, library_)
}

// libraryImport holds an import of a library to the one form the compiler follows: names,
// as they are.
func (c *ruleChecker) libraryImport(s *node) {
	clause := s.child(kImportClause)
	if clause != nil {
		for _, k := range clause.kids {
			if k.kind != kNamedImports {
				continue
			}
			for _, spec := range k.kids {
				if len(slices.DeleteFunc(slices.Clone(spec.kids), func(n *node) bool { return n.kind != kIdentifier })) != 1 {
					c.fail(spec, "a library's names are imported as they are, without `as`")
				}
			}
			if len(clause.kids) == 1 {
				return
			}
		}
	}
	c.fail(s, "import what you use by name: `import { name } from \"std/...\"`")
}
