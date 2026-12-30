// What has passed before. A program is skipped only when everything that could change its result
// is byte for byte what it was when it passed:
//   - its source and imports, its expected output, the compiler, prelude and checker: then it is
//     not even compiled;
//   - or, after compiling, the Go written for it, the runtime, Go and the expected output: then
//     it is not built or run. So a change to the compiler reruns the programs whose Go it changed.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"hash"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// passes is the record of what passed, kept in .build/passed; `dev clean` forgets it.
type passes struct {
	mu          sync.Mutex
	path        string
	known       map[string]struct{}
	fresh       []string
	front, back string // what every compile, and every build and run, depends on
	forced      bool   // --all: run everything, and still record what passes
}

var zeroSep = [1]byte{0}

// stamp names a list of texts without converting strings to []byte copies.
func stamp(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		_, _ = io.WriteString(h, p)
		_, _ = h.Write(zeroSep[:])
	}
	var sum [sha256.Size]byte
	return hex.EncodeToString(h.Sum(sum[:0]))
}

// hashFile streams a file directly into h using the caller's reusable buffer (zero full-file alloc).
func hashFile(h hash.Hash, path string, buf []byte) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	_, copyErr := io.CopyBuffer(h, f, buf)
	closeErr := f.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

// files names the contents of every file under the folders that keep accepts, streaming
// directly into SHA-256 through a single reusable 32 KB buffer.
func files(keep func(path string) bool, folders ...string) (string, error) {
	h := sha256.New()
	buf := make([]byte, 32<<10)
	for _, top := range folders {
		err := filepath.WalkDir(top, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !keep(path) {
				return err
			}
			_, _ = io.WriteString(h, path)
			_, _ = h.Write(zeroSep[:])
			if err := hashFile(h, path, buf); err != nil {
				return err
			}
			_, _ = h.Write(zeroSep[:])
			return nil
		})
		if err != nil {
			return "", err
		}
	}
	var sum [sha256.Size]byte
	return hex.EncodeToString(h.Sum(sum[:0])), nil
}

// passesCache avoids re-reading the ~13 MB .build/passed file and re-hashing the ~12 MB
// langc binary multiple times within a single `dev verify` invocation (accept -> guide -> runExamples).
var (
	passesCacheMu sync.Mutex
	passesCache   = map[string]*passes{}
)

// loadPasses reads the record and works out what the programs depend on.
func loadPasses(root, compiler string, forced bool) (*passes, error) {
	cacheKey := root + "\x00" + compiler
	if forced {
		cacheKey += "\x001"
	}
	passesCacheMu.Lock()
	if cached, ok := passesCache[cacheKey]; ok {
		passesCacheMu.Unlock()
		return cached, nil
	}
	passesCacheMu.Unlock()

	p := &passes{path: filepath.Join(root, ".build", "passed"), forced: forced}
	every := func(string) bool { return true }
	// Stream the ~12 MB langc binary directly into SHA-256 instead of copying it 3x in RAM.
	binHash := sha256.New()
	buf := make([]byte, 32<<10)
	if err := hashFile(binHash, compiler, buf); err != nil {
		return nil, err
	}
	var binSum [sha256.Size]byte
	binaryDigest := hex.EncodeToString(binHash.Sum(binSum[:0]))

	prelude, err := files(every, filepath.Join(root, "prelude"))
	if err != nil {
		return nil, err
	}
	runtimeDigest, err := files(func(path string) bool { return strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") }, filepath.Join(root, "rt"))
	if err != nil {
		return nil, err
	}
	version, err := command(root, nil, "go", "version")
	if err != nil {
		return nil, err
	}
	// how a result is judged is part of what made it pass
	judge, err := files(func(path string) bool {
		return filepath.Base(path) == "judge.go"
	}, filepath.Join(root, "tools", "dev"))
	if err != nil {
		return nil, err
	}
	// the checker's version: npm writes down every package it installed
	checkerHash := sha256.New()
	_ = hashFile(checkerHash, filepath.Join(root, "node_modules", ".package-lock.json"), buf)
	var chkSum [sha256.Size]byte
	checkerDigest := hex.EncodeToString(checkerHash.Sum(chkSum[:0]))

	p.back = stamp(version, runtimeDigest, judge)
	p.front = stamp(p.back, binaryDigest, prelude, checkerDigest, os.Getenv("TSC"))

	// Single read + zero-copy line slicing into a pre-sized map eliminates ~200K per-line
	// heap string allocations and ~15 map rehashes on a 13 MB .build/passed file.
	data, err := os.ReadFile(p.path)
	if os.IsNotExist(err) {
		p.known = map[string]struct{}{}
	} else if err != nil {
		return nil, err
	} else {
		text := string(data)
		p.known = make(map[string]struct{}, len(text)/65+16)
		for line := range strings.SplitSeq(text, "\n") {
			if len(line) > 0 {
				p.known[line] = struct{}{}
			}
		}
	}

	passesCacheMu.Lock()
	passesCache[cacheKey] = p
	passesCacheMu.Unlock()
	return p, nil
}

// has reports that this passed before and may be skipped.
func (p *passes) has(key string) bool {
	if p == nil || key == "" || p.forced {
		return false
	}
	p.mu.Lock()
	_, ok := p.known[key]
	p.mu.Unlock()
	return ok
}

// add records what has just passed.
func (p *passes) add(keys ...string) {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, key := range keys {
		if key != "" {
			if _, ok := p.known[key]; !ok {
				p.known[key] = struct{}{}
				p.fresh = append(p.fresh, key)
			}
		}
	}
}

// save appends the new passes to the record.
func (p *passes) save() error {
	if p == nil {
		return nil
	}
	p.mu.Lock()
	if len(p.fresh) == 0 {
		p.mu.Unlock()
		return nil
	}
	batch := strings.Join(p.fresh, "\n") + "\n"
	p.fresh = nil
	p.mu.Unlock()

	f, err := os.OpenFile(p.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.WriteString(f, batch); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// importPath finds the files a program names by a path.
var importPath = regexp.MustCompile(`from\s+["'](\.[^"']*)["']`)

// sources names a program together with every file it imports, hashing bytes directly
// without intermediate string conversions.
func sources(path string, seen map[string]bool) string {
	h := sha256.New()
	if !hashSources(h, path, seen) {
		return ""
	}
	var sum [sha256.Size]byte
	return hex.EncodeToString(h.Sum(sum[:0]))
}

func hashSources(h hash.Hash, path string, seen map[string]bool) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	seen[path] = true
	_, _ = io.WriteString(h, filepath.Base(path))
	_, _ = h.Write(zeroSep[:])
	_, _ = h.Write(data)
	_, _ = h.Write(zeroSep[:])
	for _, m := range importPath.FindAllSubmatch(data, -1) {
		next := filepath.Join(filepath.Dir(path), string(m[1]))
		if !strings.HasSuffix(next, ".ts") {
			next += ".ts"
		}
		if !seen[next] && !hashSources(h, next, seen) {
			return false
		}
	}
	return true
}
