// Keeping the tree clean: the gate refuses a repository that holds what a tool made, and removes
// what it built once everything has passed.
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// binaries are how a Go or C program begins, on Linux and on macOS.
var binaries = [][]byte{[]byte("\x7fELF"), {0xcf, 0xfa, 0xed, 0xfe}, {0xca, 0xfe, 0xba, 0xbe}}

// leftover says why a tracked file should not be in the repository, or nothing.
func leftover(repo, path string) string {
	switch {
	case filepath.Base(path) == ".DS_Store":
		return "a file the desktop made"
	case slices.Contains([]string{".log", ".pgo", ".prof", ".orig", ".rej"}, filepath.Ext(path)):
		return "output of a run"
	case slices.Contains([]string{".py", ".sh"}, filepath.Ext(path)):
		return "a script that is not Go"
	case strings.HasSuffix(path, ".json") && path != "lang/package.json" &&
		(filepath.Dir(path) == "lang" || strings.HasPrefix(path, "lang/examples/")):
		return "what an example wrote when run by hand"
	case strings.HasPrefix(path, "lang/bench/profiles/") || path == "lang/bench/endtoend.md":
		return "a report of one machine on one day"
	case strings.Contains(path, "node_modules/") || strings.Contains(path, ".build/"):
		return "something downloaded or built"
	}
	f, err := os.Open(filepath.Join(repo, path))
	if err != nil {
		return "" // removed and not yet staged
	}
	var start [4]byte
	_, err = io.ReadFull(f, start[:])
	_ = f.Close()
	if err == nil && slices.ContainsFunc(binaries, func(b []byte) bool { return bytes.Equal(b, start[:]) }) {
		return "a built program"
	}
	return ""
}

// leftovers fails when the repository tracks a file that a tool or a run made. Outside a
// repository, as in the Docker image, there is nothing to ask.
func leftovers(root string) error {
	repo := filepath.Dir(root)
	out, err := command(repo, nil, "git", "ls-files", "-z")
	if err != nil {
		fmt.Println("not a git repository: nothing is tracked")
		return nil
	}
	trimmed := strings.TrimSuffix(out, "\x00")
	if trimmed == "" {
		return nil
	}
	paths := strings.Split(trimmed, "\x00")
	hits := make([]string, len(paths))
	each(len(paths), func(i int) {
		if why := leftover(repo, paths[i]); why != "" {
			hits[i] = paths[i] + ": " + why
		}
	})
	var found []string
	for _, h := range hits {
		if h != "" {
			found = append(found, h)
		}
	}
	if len(found) > 0 {
		return fmt.Errorf("tracked files that should not be; remove them and, if a run makes them again, ignore them:\n  %s", strings.Join(found, "\n  "))
	}
	return nil
}

// tidy removes what the checks built. It keeps the record of what passed, the compiler and the
// list of Go's library files, which spare the next run work.
func tidy(root string) error {
	build := filepath.Join(root, ".build")
	entries, err := os.ReadDir(build)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !slices.Contains([]string{"passed", "langc", "exports"}, e.Name()) {
			if err := os.RemoveAll(filepath.Join(build, e.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}
