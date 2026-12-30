package refine

import (
	"path/filepath"
	"strings"
	"testing"
)

func testLibs(t *testing.T) Libraries {
	t.Helper()
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	return Prepare(root)
}

func TestSoundnessR2FoldInitialClosureNotLent(t *testing.T) {
	// R2: Fold's Args[0] is an escaping initial accumulator closure, NOT a lent callback.
	// The list captured by Args[0] must stay shared and NEVER be mutated via SetOwned.
	src := `package main

import "lang/rt"

var ctx__ rt.Env

func test() rt.Int {
	xs := rt.ListOf(rt.Int(10), rt.Int(20))
	fn := rt.ListOf(rt.Int(1)).Fold(func() rt.Int { return xs.At(0) }, func(acc func() rt.Int, _ rt.Int) func() rt.Int { return acc })
	ys := xs.Set(0, 99)
	_ = ys
	return fn()
}

func main() {
	_ = test()
}
`
	out, _, err := Source(testLibs(t), []byte(src))
	if err != nil {
		t.Fatalf("refine.Source failed: %v", err)
	}
	if strings.Contains(string(out), "SetOwned") {
		t.Fatalf("R2 regression: Fold Args[0] closure capture allowed xs.SetOwned:\n%s", out)
	}
}

func TestSoundnessR3R4R15FieldwiseGuardsAndRefReuse(t *testing.T) {
	// R3: closure capturing `b` must prevent `b := l.At(0)` -> `l.Ref(0)`.
	t.Run("R3_closure_capture", func(t *testing.T) {
		src := `package main

import "lang/rt"

type Rec struct { A, B rt.Int }

func f(l rt.List[Rec]) (rt.List[Rec], func() rt.Int) {
	b := l.At(0)
	cb := func() rt.Int { return b.A }
	l = l.SetOwned(0, Rec{A: b.A.Add(1), B: b.B})
	return l, cb
}

func main() {
	l, cb := f(rt.ListOf(Rec{A: 1, B: 2}))
	_, _ = l, cb()
}
`
		out, _, err := Source(testLibs(t), []byte(src))
		if err != nil {
			t.Fatalf("refine.Source failed: %v", err)
		}
		if strings.Contains(string(out), ".Ref(") {
			t.Fatalf("R3 regression: fieldwise turned closure-captured read into live Ref:\n%s", out)
		}
	})

	// R4: multi-assign sibling RHS reading `b.A` must NOT let fieldwise mutate `l` first.
	t.Run("R4_multi_assign_sibling", func(t *testing.T) {
		src := `package main

import "lang/rt"

type Rec struct { A, B rt.Int }

func f(l rt.List[Rec]) (rt.List[Rec], rt.Int) {
	b := l.At(0)
	var out rt.Int
	l, out = l.SetOwned(0, Rec{A: 99, B: b.B}), b.A
	return l, out
}

func main() {
	l, v := f(rt.ListOf(Rec{A: 1, B: 2}))
	_, _ = l, v
}
`
		out, _, err := Source(testLibs(t), []byte(src))
		if err != nil {
			t.Fatalf("refine.Source failed: %v", err)
		}
		if strings.Contains(string(out), ".Ref(") {
			t.Fatalf("R4 regression: fieldwise mutated before sibling RHS read b.A:\n%s", out)
		}
	})

	// R15: UpdateOwned with `_` parameter must still compile cleanly.
	t.Run("R15_blank_param", func(t *testing.T) {
		src := `package main

import "lang/rt"

type Rec struct { A, B rt.Int }

func f(l rt.List[Rec]) rt.List[Rec] {
	return l.UpdateOwned(0, func(_ Rec) Rec { return Rec{A: 7, B: 8} })
}

func main() {
	_ = f(rt.ListOf(Rec{A: 1, B: 2}))
}
`
		out, _, err := Source(testLibs(t), []byte(src))
		if err != nil {
			t.Fatalf("R15 regression: blank param failed refinement: %v", err)
		}
		if strings.Contains(string(out), "_ != nil") {
			t.Fatalf("R15 regression: generated invalid `_ != nil`:\n%s", out)
		}
	})

	// OPT-C4: clean fieldwise update reuses `Ref(i)` pointer directly without calling `Slot(i)`.
	t.Run("OPTC4_reuse_ref", func(t *testing.T) {
		src := `package main

import "lang/rt"

type Rec struct { A, B rt.Int }

func f(l rt.List[Rec], i rt.Int) rt.List[Rec] {
	b := l.At(i)
	return l.SetOwned(i, Rec{A: b.A.Add(1), B: b.B})
}

func main() {
	_ = f(rt.ListOf(Rec{A: 1, B: 2}), 0)
}
`
		out, counts, err := Source(testLibs(t), []byte(src))
		if err != nil {
			t.Fatalf("OPT-C4 refine failed: %v", err)
		}
		if counts["by-field"] == 0 || !strings.Contains(string(out), ".Ref(") {
			t.Fatalf("expected by-field with Ref, got counts=%v:\n%s", counts, out)
		}
		if strings.Contains(string(out), ".Slot(") {
			t.Fatalf("OPT-C4 expected Ref pointer reuse without redundant Slot():\n%s", out)
		}
	})
}

func TestSoundnessR6SwitchCaseLiveness(t *testing.T) {
	// R6: `case xs.Set(0, 99).At(0):` followed by `default: return xs.At(0)` MUST keep Set (not SetOwned).
	src := `package main

import "lang/rt"

func f(tag rt.Int) rt.Int {
	xs := rt.ListOf(rt.Int(1), rt.Int(2))
	switch tag {
	case xs.Set(0, 99).At(0):
		return 100
	default:
		return xs.At(0)
	}
}

func main() {
	_ = f(1)
}
`
	out, _, err := Source(testLibs(t), []byte(src))
	if err != nil {
		t.Fatalf("refine.Source failed: %v", err)
	}
	if strings.Contains(string(out), "SetOwned") {
		t.Fatalf("R6 regression: switch case expression mutated xs live in default:\n%s", out)
	}
}

func TestSoundnessR7DeferGoEscape(t *testing.T) {
	// R7: `defer readFirst(xs)` runs AFTER `xs.Set(0, 99)` so xs MUST NOT be mutated via SetOwned.
	src := `package main

import "lang/rt"

func readFirst(xs rt.List[rt.Int]) rt.Int {
	return xs.At(0)
}

func f() rt.List[rt.Int] {
	xs := rt.ListOf(rt.Int(1), rt.Int(2))
	defer readFirst(xs)
	return xs.Set(0, 99)
}

func main() {
	_ = f()
}
`
	out, _, err := Source(testLibs(t), []byte(src))
	if err != nil {
		t.Fatalf("refine.Source failed: %v", err)
	}
	if strings.Contains(string(out), "SetOwned") {
		t.Fatalf("R7 regression: deferred readFirst allowed xs.SetOwned:\n%s", out)
	}
}

func TestSoundnessR8AccumulatorsLabeledBreak(t *testing.T) {
	// R8: labeled `break outer` skips post-loop `acc = b.String()` so inner loop MUST NOT turn into Builder.
	src := `package main

import "lang/rt"

func f(n rt.Int) string {
	acc := ""
outer:
	for i := rt.Int(0); i < n; i++ {
		for j := rt.Int(0); j < n; j++ {
			acc = acc + "x"
			if j == 1 {
				break outer
			}
		}
	}
	return acc
}

func main() {
	_ = f(3)
}
`
	out, _, err := Source(testLibs(t), []byte(src))
	if err != nil {
		t.Fatalf("refine.Source failed: %v", err)
	}
	if strings.Contains(string(out), "strings.Builder") {
		t.Fatalf("R8 regression: string accumulator used Builder across labeled break:\n%s", out)
	}
}

func TestSoundnessR9TidySelfAssign(t *testing.T) {
	// R9: `x := ...; _ = x; x = x` must NEVER leave `x` declared-and-not-used.
	src := `package main

import "lang/rt"

func f(xs rt.List[rt.Int]) {
	x := xs.Clone()
	_ = x
	x = x
}

func main() {
	f(rt.ListOf(rt.Int(1)))
}
`
	out, _, err := Source(testLibs(t), []byte(src))
	if err != nil {
		t.Fatalf("R9 regression: tidy broke self-assign compilation: %v\n%s", err, out)
	}
}

func TestSoundnessR10GenericIndexExprSortedNumbers(t *testing.T) {
	// R10: generic `rt.SortedNumbers[rt.Int](xs)` must not panic in inPlace.
	src := `package main

import "lang/rt"

func f() rt.List[rt.Int] {
	xs := rt.ListOf(rt.Int(3), rt.Int(1), rt.Int(2))
	return rt.SortedNumbers[rt.Int](xs)
}

func main() {
	_ = f()
}
`
	out, _, err := Source(testLibs(t), []byte(src))
	if err != nil {
		t.Fatalf("R10 regression: generic IndexExpr failed: %v", err)
	}
	if !strings.Contains(string(out), "SortedOwned") {
		t.Fatalf("R10 expected SortedNumbers[rt.Int] -> SortedOwned:\n%s", out)
	}
}

func TestSoundnessR11PropagateCopiesIncDec(t *testing.T) {
	// R11: `x := y; y++; return use(x)` must NOT replace x with y!
	src := `package main

import "lang/rt"

func use(a rt.Int) rt.Int { return a }

func f(y rt.Int) rt.Int {
	x := y
	y++
	_ = y
	return use(x)
}

func main() {
	_ = f(5)
}
`
	out, _, err := Source(testLibs(t), []byte(src))
	if err != nil {
		t.Fatalf("refine.Source failed: %v", err)
	}
	if strings.Contains(string(out), "use(y)") {
		t.Fatalf("R11 regression: propagateCopies ignored y++ and turned use(x) into use(y):\n%s", out)
	}
}

func TestSoundnessR18DisallowedImportBeforeTypecheck(t *testing.T) {
	src := `package main

import "os/exec"

func main() { _ = exec.Command }
`
	if _, _, err := Source(testLibs(t), []byte(src)); err == nil || !strings.Contains(err.Error(), "security: generated code imports") {
		t.Fatalf("R18 expected security import rejection, got: %v", err)
	}
}
