package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestToldHandlesLineDirectives(t *testing.T) {
	root := "/repo/lang"
	main := filepath.Join(root, ".build", "profile", "foo", "main.go")
	report := strings.Join([]string{
		"# command-line-arguments",
		"./rt/core.go:569:6: can inline rt.List.Set",
		".build/profile/foo/@/15/foo.ts:3[/repo/lang/.build/profile/foo/main.go:100:18]: make([]int, n) escapes to heap",
		".build/profile/foo/@/22/foo.ts:9[/repo/lang/.build/profile/foo/main.go:142:6]: cannot inline step: function too complex",
		".build/profile/foo/main.go:200:12: Found IsInBounds",
		"./other/main.go:10:2: x escapes to heap",
	}, "\n")

	got := told(root, main, report)
	if len(got) != 3 {
		t.Fatalf("told returned %d lines (%v), want 3", len(got), got)
	}
	wantPrefix := filepath.Join(".build", "profile", "foo", "main.go")
	if !strings.HasPrefix(got[0], wantPrefix+":100:18: make([]int, n) escapes to heap") {
		t.Errorf("got[0] = %q", got[0])
	}
	if !strings.HasPrefix(got[1], wantPrefix+":142:6: cannot inline step") {
		t.Errorf("got[1] = %q", got[1])
	}
	if !strings.HasPrefix(got[2], wantPrefix+":200:12: Found IsInBounds") {
		t.Errorf("got[2] = %q", got[2])
	}
}

func TestCountClosures(t *testing.T) {
	code := `package main
type S struct { Run func(int) int }
func top(a int, f func(int) int) int {
	x := func() int {
		if a > 0 { return 1 }
		return 0
	}()
	y := func(v int) int { return v + 1 }
	return x + y(a) + f(a)
}
func helper() int { return 42 }
`
	cond, other := countClosures(code)
	if cond != 1 || other != 1 {
		t.Fatalf("countClosures = (%d, %d), want (1, 1)", cond, other)
	}
}

func TestRunExamplesRejectsUnknownFlags(t *testing.T) {
	if err := runExamples("/nonexistent", []string{"--bogus-flag"}); err == nil || !strings.Contains(err.Error(), "unknown flag") {
		t.Fatalf("expected unknown flag error, got %v", err)
	}
	if err := runExamples("/nonexistent", []string{"--opt"}); err == nil || !strings.Contains(err.Error(), "--opt") {
		t.Fatalf("expected missing --opt value error, got %v", err)
	}
}

func TestCombineRejectsNonPositiveSize(t *testing.T) {
	dir := t.TempDir()
	for _, bad := range []string{"0", "-3", "abc"} {
		if err := combine("", []string{dir, bad}); err == nil {
			t.Errorf("combine with size %q succeeded, want error", bad)
		}
	}
}
