// Stage two of the compiler on its own, for testing its rewrites.
//
// Usage, from lang/ (or anywhere inside the repository):
//
//	go run ./refine/tool file.go    rewrite file.go atomically in place; counts of each
//	                                rewrite, as JSON, go to standard error
//
// The file is Go as stage one writes it. Exit status: 0 done, 1 an error, 2 wrong usage.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"

	"lang/refine"
)

// findLangRoot locates the `lang/` module directory containing `rt/` starting from
// `LANG_ROOT`, the input file's directory, or the current working directory (`R19`).
func findLangRoot(inputPath string) string {
	if env := os.Getenv("LANG_ROOT"); env != "" {
		return env
	}
	candidates := []string{}
	if abs, err := filepath.Abs(inputPath); err == nil {
		candidates = append(candidates, filepath.Dir(abs))
	}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, wd)
	}
	for _, start := range candidates {
		for dir := start; ; dir = filepath.Dir(dir) {
			if _, err := os.Stat(filepath.Join(dir, "rt", "core.go")); err == nil {
				return dir
			}
			if _, err := os.Stat(filepath.Join(dir, "lang", "rt", "core.go")); err == nil {
				return filepath.Join(dir, "lang")
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
		}
	}
	return "."
}

// writeAtomic replaces path with data via a same-directory temp file + rename,
// preserving existing file permissions (`R19`).
func writeAtomic(path string, data []byte) error {
	mode := os.FileMode(0o644)
	if st, err := os.Stat(path); err == nil {
		mode = st.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".refine-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		os.Remove(tmpName)
		return err
	}
	return nil
}

// main runs Stage-2 refinement on a single generated Go file and prints JSON rewrite counts.
func main() {
	if os.Getenv("GOGC") == "" {
		debug.SetGCPercent(400)
	}
	if len(os.Args) != 2 || os.Args[1] == "-h" || os.Args[1] == "--help" {
		fmt.Fprintln(os.Stderr, "usage: refine file.go")
		if len(os.Args) == 2 {
			os.Exit(0)
		}
		os.Exit(2)
	}
	target := os.Args[1]
	src, err := os.ReadFile(target)
	if err == nil {
		var out []byte
		var counts map[string]int
		root := findLangRoot(target)
		if out, counts, err = refine.Source(refine.Prepare(root), src); err == nil {
			if err = writeAtomic(target, out); err == nil {
				report, _ := json.Marshal(counts)
				fmt.Fprintln(os.Stderr, string(report))
			}
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "refine:", err)
		os.Exit(1)
	}
}
