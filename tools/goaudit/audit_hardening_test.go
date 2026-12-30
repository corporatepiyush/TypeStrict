package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func auditSnippet(t *testing.T, src string, askCompiler bool) []reported {
	t.Helper()
	dir := t.TempDir()
	mod := filepath.Join(dir, "go.mod")
	if err := os.WriteFile(mod, []byte("module sample\n\ngo 1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "main.go")
	if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	units, _, left, err := load(dir, []string{file}, askCompiler)
	if err != nil || left != 0 || len(units) != 1 {
		t.Fatalf("load snippet failed: err=%v left=%d units=%d", err, left, len(units))
	}
	return collect(t, units)
}

func hasCheck(found []reported, id string) bool {
	for _, f := range found {
		if f.id == id {
			return true
		}
	}
	return false
}

// TestG1BorrowDoesNotRelease verifies that passing an open file to a borrowing stdlib
// function (io.ReadAll, bufio.NewScanner, json.NewDecoder) still flags file-not-closed.
func TestG1BorrowDoesNotRelease(t *testing.T) {
	bad := `package main
import (
	"io"
	"os"
)
func leak() ([]byte, error) {
	f, err := os.Open("a.txt")
	if err != nil {
		return nil, err
	}
	return io.ReadAll(f)
}
func main() {}
`
	if found := auditSnippet(t, bad, false); !hasCheck(found, "file-not-closed") {
		t.Fatalf("G1 regression: expected file-not-closed when passing *os.File to io.ReadAll, got %v", found)
	}

	good := `package main
import (
	"io"
	"os"
)
func closed() ([]byte, error) {
	f, err := os.Open("a.txt")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}
func main() {}
`
	if found := auditSnippet(t, good, false); hasCheck(found, "file-not-closed") {
		t.Fatalf("G1 false positive: deferred Close should suppress file-not-closed, got %v", found)
	}
}

// TestG2BitmaskCFGJoin verifies bitmask containment checks across CFG joins.
func TestG2BitmaskCFGJoin(t *testing.T) {
	src := `package main
import "sync"
func work() (int, error) { return 0, nil }
func overwrittenAtJoin(flag bool) error {
	_, err := work()
	if flag {
		if err != nil {
			return err
		}
	}
	// On the !flag path, err is still open; at join state is open|handled.
	_, err = work()
	return err
}
type box struct{ mu sync.Mutex }
func (b *box) inner() {
	b.mu.Lock()
	b.mu.Unlock()
}
func (b *box) outer(cond bool) {
	b.mu.Lock()
	if cond {
		b.mu.Unlock()
	}
	// On the !cond path, b.mu is still locked; at join state is open|released.
	b.inner()
}
func main() {}
`
	found := auditSnippet(t, src, false)
	if !hasCheck(found, "error-overwritten") {
		t.Fatalf("G2 regression: expected error-overwritten across CFG join, got %v", found)
	}
	if !hasCheck(found, "deadlock-through-call") {
		t.Fatalf("G2 regression: expected deadlock-through-call across CFG join, got %v", found)
	}
}

// TestG3PerChannelTaintAndSwap verifies that filepath.Base clears path taint only
// (never SQL/command taint) and parallel swap `a, b = b, a` preserves taint accurately.
func TestG3PerChannelTaintAndSwap(t *testing.T) {
	src := `package main
import (
	"database/sql"
	"net/http"
	"os"
	"path/filepath"
)
func sqliBypass(db *sql.DB, r *http.Request) {
	q := filepath.Base(r.FormValue("q"))
	_, _ = db.Query("SELECT " + q)
}
func swapTaint(r *http.Request) {
	a := r.FormValue("name")
	b := "safe.txt"
	a, b = b, a
	_, _ = os.ReadFile(b)
}
func pathCleanStaysClean(r *http.Request) {
	p := filepath.Base(r.FormValue("file"))
	_, _ = os.ReadFile(p)
}
func main() {}
`
	found := auditSnippet(t, src, false)
	if !hasCheck(found, "untrusted-query") {
		t.Fatalf("G3 regression: filepath.Base must not clear SQL taint, got %v", found)
	}
	if !hasCheck(found, "untrusted-path") {
		t.Fatalf("G3 regression: parallel swap a, b = b, a must carry taint to b, got %v", found)
	}
	// Ensure pathCleanStaysClean did not fire untrusted-path (only swapTaint line ~16 should).
	for _, f := range found {
		if f.id == "untrusted-path" && f.line >= 18 {
			t.Fatalf("G3 false positive: filepath.Base should still clear untrusted-path, fired at line %d", f.line)
		}
	}
}

// TestG4LookConcurrentNoRace exercises look() with multiple workers writing to a shared buffer.
func TestG4LookConcurrentNoRace(t *testing.T) {
	dirs := make([]string, 6)
	for i := range dirs {
		d := t.TempDir()
		code := `package p
func grow(xs []string) string {
	s := ""
	for _, x := range xs {
		s += x
	}
	return s
}
`
		if err := os.WriteFile(filepath.Join(d, "a.go"), []byte(code), 0o644); err != nil {
			t.Fatal(err)
		}
		dirs[i] = d
	}
	var buf bytes.Buffer
	if err := look(dirs, []string{"string-grow"}, 4, &buf); err != nil {
		t.Fatalf("look failed: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != len(dirs) {
		t.Fatalf("G4 regression: expected %d findings from concurrent look(), got %d:\n%s", len(dirs), len(lines), buf.String())
	}
}

// TestG5OwnResolvesMethodsAndMultiGenerics verifies u.own() and guard.go on struct methods.
func TestG5OwnResolvesMethodsAndMultiGenerics(t *testing.T) {
	src := `package main
import "sync"
type reg struct {
	mu    sync.Mutex
	count int
}
func (r *reg) add() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.count++
}
func (r *reg) deepLockedHelper() int { return r.count }
func (r *reg) midHelper() int        { return r.deepLockedHelper() }
func (r *reg) total() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.midHelper()
}
func pair[A, B any](a A, b B) (A, B) { return a, b }
func main() {
	var r reg
	r.add()
	_ = r.total()
	_, _ = pair[int, string](1, "ok")
}
`
	found := auditSnippet(t, src, false)
	if hasCheck(found, "field-guarded-elsewhere") {
		t.Fatalf("G5 regression: deepLockedHelper is only called under lock via midHelper -> total, got %v", found)
	}
}

// TestG6SymlinkCompilerFactsAndDotImport verifies symlink path canonicalization and dot-imported rand.
func TestG6SymlinkCompilerFactsAndDotImport(t *testing.T) {
	src := `package main
import . "math/rand"
func makeToken() int {
	token := Intn(100)
	return token
}
func main() { _ = makeToken() }
`
	// Must not panic on dot-imported math/rand.
	_ = auditSnippet(t, src, false)

	// Verify canonicalPath unifies a symlinked directory with its resolved target.
	realDir := t.TempDir()
	realFile := filepath.Join(realDir, "a.go")
	if err := os.WriteFile(realFile, []byte("package main\nfunc main(){}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	linkDir := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(realDir, linkDir); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	if canonicalPath(filepath.Join(linkDir, "a.go")) != canonicalPath(realFile) {
		t.Fatalf("G6 regression: canonicalPath did not match symlink %q vs %q",
			canonicalPath(filepath.Join(linkDir, "a.go")), canonicalPath(realFile))
	}
}

// TestG7NoMapOrTimePtrFalsePositives verifies copy-by-hand/fill-by-hand stay silent on maps
// and time-compared-with-equals stays silent on *time.Time pointers.
func TestG7NoMapOrTimePtrFalsePositives(t *testing.T) {
	src := `package main
import "time"
func copyMap(dst, src map[string]int) {
	for k, v := range src {
		dst[k] = v
	}
}
func fillMap(dst map[string]int) {
	for k := range dst {
		dst[k] = 0
	}
}
func ptrEq(a, b *time.Time) bool {
	return a == b
}
func main() {}
`
	found := auditSnippet(t, src, false)
	for _, bad := range []string{"copy-by-hand", "fill-by-hand", "time-compared-with-equals"} {
		if hasCheck(found, bad) {
			t.Fatalf("G7 false positive: %s fired on map or *time.Time: %v", bad, found)
		}
	}
}

// TestG8ProvenListAndG10ChannelFixes verifies `-proven -list` filters output and
// `make(chan int, 0)` is treated as unbuffered by sender-left-blocked.
func TestG8ProvenListAndG10ChannelFixes(t *testing.T) {
	// G8: -proven -list must output only the proven checks.
	cmd := exec.Command("go", "run", ".", "-proven", "-list")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go run . -proven -list failed: %v\n%s", err, out)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) != len(proven) {
		t.Fatalf("G8 regression: -proven -list printed %d checks, want %d:\n%s", len(lines), len(proven), out)
	}

	// G10: make(chan int, 0) is unbuffered, and `p := <-ptrCh` is unknown (not guaranteed non-nil).
	src := `package main
import "context"
func zeroCap(ctx context.Context) int {
	ch := make(chan int, 0)
	go func() { ch <- 1 }()
	select {
	case v := <-ch:
		return v
	case <-ctx.Done():
		return 0
	}
}
func main() {}
`
	if found := auditSnippet(t, src, false); !hasCheck(found, "sender-left-blocked") {
		t.Fatalf("G10 regression: expected sender-left-blocked on make(chan int, 0), got %v", found)
	}
}
