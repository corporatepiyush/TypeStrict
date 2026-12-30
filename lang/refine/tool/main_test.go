package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFindLangRootAndWriteAtomic(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := findLangRoot(filepath.Join(wd, "main.go"))
	if _, err := os.Stat(filepath.Join(root, "rt", "core.go")); err != nil {
		t.Fatalf("findLangRoot(%q) = %q, missing rt/core.go: %v", wd, root, err)
	}

	dir := t.TempDir()
	target := filepath.Join(dir, "sample.go")
	if err := os.WriteFile(target, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeAtomic(target, []byte("new content")); err != nil {
		t.Fatalf("writeAtomic failed: %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new content" {
		t.Fatalf("got %q, want %q", got, "new content")
	}
	st, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("writeAtomic did not preserve mode 0600, got %o", st.Mode().Perm())
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".refine-") {
			t.Fatalf("leftover temp file %s", e.Name())
		}
	}
}
