package main

import (
	"os"
	"path/filepath"
	"testing"
)

// BenchmarkCompile compiles the largest programs, both stages: what there is to profile.
func BenchmarkCompile(b *testing.B) {
	root, err := filepath.Abs("..")
	if err != nil {
		b.Fatal(err)
	}
	os.Setenv("LANG_ROOT", root)
	for _, program := range []string{"apps/docstore/main.ts", "lang/bench/apps/docs_memory.ts"} {
		file := filepath.Join(root, "..", program)
		b.Run(filepath.Base(program), func(b *testing.B) {
			for b.Loop() {
				if _, errors := compile(root, file, false, optimisations("")); len(errors) > 0 {
					b.Fatal(errors)
				}
			}
		})
	}
}
