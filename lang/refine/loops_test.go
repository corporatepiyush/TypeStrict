package refine

import (
	"strings"
	"testing"
)

func TestConstGlobalsAndNavierArithmetic(t *testing.T) {
	code, counts := refineSource(t, `
var ctx__ rt.Env
var n rt.Int
var row rt.Int

func ix(ctx__ rt.Env, i rt.Int, j rt.Int) rt.Int {
	return i.Add(row.Mul(j))
}

func solveRow(ctx__ rt.Env, x__ rt.List[float64], j__ rt.Int, i__ rt.Int) rt.List[float64] {
	for {
		rt.Check(ctx__)
		if n < i__ {
			return x__
		}
		at := ix(ctx__, i__, j__)
		v := x__.At(at.Add(rt.Int(1))) + x__.At(at.Sub(row)) + x__.At(at.Add(row))
		x__, j__, i__ = x__.SetOwned(at, v), j__, i__.Add(rt.Int(1))
		continue
	}
}

func sweep(ctx__ rt.Env, x__ rt.List[float64], j__ rt.Int) rt.List[float64] {
	for {
		rt.Check(ctx__)
		if n < j__ {
			return x__
		}
		x__, j__ = solveRow(ctx__, x__, j__, rt.Int(1)), j__.Add(rt.Int(1))
		continue
	}
}

func run(ctx__ rt.Env) rt.List[float64] {
	return sweep(ctx__, rt.Filled(rt.Int(17000), float64(0)), rt.Int(1))
}
`)
	_ = code
	_ = counts
	// Test with main() setup prefix as emitted by Stage 1
	src := `package main

import "lang/rt"

var ctx__ rt.Env
var n rt.Int
var row rt.Int

func ix(ctx__ rt.Env, i rt.Int, j rt.Int) rt.Int {
	return i.Add(row.Mul(j))
}

func solveRow(ctx__ rt.Env, x__ rt.List[float64], j__ rt.Int, i__ rt.Int) rt.List[float64] {
	for {
		rt.Check(ctx__)
		if n < i__ {
			return x__
		}
		at := ix(ctx__, i__, j__)
		v := x__.At(at.Add(rt.Int(1))) + x__.At(at.Sub(row)) + x__.At(at.Add(row))
		x__, j__, i__ = x__.SetOwned(at, v), j__, i__.Add(rt.Int(1))
		continue
	}
}

func sweep(ctx__ rt.Env, x__ rt.List[float64], j__ rt.Int) rt.List[float64] {
	for {
		rt.Check(ctx__)
		if n < j__ {
			return x__
		}
		x__, j__ = solveRow(ctx__, x__, j__, rt.Int(1)), j__.Add(rt.Int(1))
		continue
	}
}

func main() {
	rt.Run(rt.IO[rt.Unit](func(ctx__ rt.Env) (rt.Unit, any) {
		n = rt.Int(128)
		row = n.Add(rt.Int(2))
		_ = sweep(ctx__, rt.Filled(rt.Int(17000), float64(0)), rt.Int(1))
		return rt.Unit{}, nil
	}))
}
`
	out, c2, err := Source(testLibraries(t), []byte(src))
	if err != nil {
		t.Fatalf("Source failed: %v", err)
	}
	got := string(out)
	if c2["const-globals"] < 2 {
		t.Fatalf("expected n and row promoted to const, counts=%v\n%s", c2, got)
	}
	if c2["inlined-leaves"] == 0 {
		t.Fatalf("expected ix inlined, counts=%v\n%s", c2, got)
	}
	if c2["check-elided"] < 2 {
		t.Fatalf("expected rt.Check(ctx__) elided in non-cancellable program, counts=%v\n%s", c2, got)
	}
	if c2["direct-writes"] == 0 {
		t.Fatalf("expected direct slice write for x__.SetOwned, counts=%v\n%s", c2, got)
	}
	solveStart := strings.Index(got, "func solveRow")
	if solveStart < 0 || strings.Contains(got[solveStart:], ".Add(") || strings.Contains(got[solveStart:], ".Sub(") || strings.Contains(got[solveStart:], ".Mul(") {
		t.Fatalf("expected ALL checked integer ops in solveRow/sweep eliminated:\n%s", got)
	}
	if strings.Contains(got, "rt.Check(") {
		t.Fatalf("expected rt.Check completely elided:\n%s", got)
	}
}

func TestElideChecksPreservesCancellablePrograms(t *testing.T) {
	src := `package main

import "lang/rt"

func spin(ctx__ rt.Env, i__ rt.Int) rt.Int {
	for {
		rt.Check(ctx__)
		if i__ >= rt.Int(10) {
			return i__
		}
		i__ = i__.Add(rt.Int(1))
		continue
	}
}

func main() {
	rt.Run(rt.IO[rt.Unit](func(ctx__ rt.Env) (rt.Unit, any) {
		_, _ = rt.Timeout_(rt.Int(100), rt.IO[rt.Int](func(c rt.Env) (rt.Int, any) {
			return spin(c, rt.Int(0)), nil
		}))(ctx__)
		return rt.Unit{}, nil
	}))
}
`
	out, counts, err := Source(testLibraries(t), []byte(src))
	if err != nil {
		t.Fatalf("Source failed: %v", err)
	}
	if counts["check-elided"] != 0 || !strings.Contains(string(out), "rt.Check(ctx__)") {
		t.Fatalf("program uses Timeout_; rt.Check MUST be preserved:\n%s", string(out))
	}
}

func TestFlattenClosuresAndFastDictAndToIntOr(t *testing.T) {
	code, counts := refineSource(t, `
func bitsInByteLoop(b__ rt.Int, m__ rt.Int, c__ rt.Int) rt.Int {
	for {
		b := b__
		m := m__
		c := c__
		if m < rt.Int(256) {
			b__, m__, c__ = b, m.ShiftLeft(rt.Int(1)), func() rt.Int {
				if !((b & m) == rt.Int(0)) {
					return c.Add(rt.Int(1))
				}
				return c
			}()
			continue
		}
		return c
	}
}

func dictAndFloat(d rt.Dict[rt.Int, rt.Int], x float64) rt.Int {
	k := rt.ToInt(x).OrElse(rt.Int(0))
	return d.Get(k).OrElse(rt.Int(-1))
}
`)
	if counts["flattened-closures"] == 0 || strings.Contains(code, "func() rt.Int") {
		t.Fatalf("expected bitsInByteLoop closure flattened, counts=%v\n%s", counts, code)
	}
	if !strings.Contains(code, "rt.ToIntOr(x, rt.Int(0))") {
		t.Fatalf("expected rt.ToIntOr rewrite:\n%s", code)
	}
	if !strings.Contains(code, "d.GetOr(k, rt.Int(-1))") {
		t.Fatalf("expected d.GetOr rewrite:\n%s", code)
	}
}

func TestBetaReduceParamIIFENestedClosure(t *testing.T) {
	code, counts := refineSource(t, `
func nestedVec(a rt.List[rt.Int]) rt.Int {
	return (func(x rt.List[rt.Int]) rt.Int {
		return (func(y rt.List[rt.Int]) rt.Int {
			return rt.SameLength(x, y).Map(func(v rt.List[rt.Int]) rt.Int {
				return v.Len()
			}).OrElse(rt.Int(-1))
		})(a.Reverse())
	})(a)
}

func wrapClosure(s func(rt.Int) string) func(any) string {
	return func(f__ func(rt.Int) string) func(any) string {
		return func(a0 any) string { return f__(a0.(rt.Int)) }
	}(s)
}
`)
	if counts["rejected"] != 0 {
		t.Fatalf("expected zero rejected passes, counts=%v\n%s", counts, code)
	}
	if strings.Contains(code, "func(x rt.List") || strings.Contains(code, "func(y rt.List") || strings.Contains(code, "func(f__ ") {
		t.Fatalf("expected parameterized IIFEs beta-reduced cleanly:\n%s", code)
	}
}
