package refine

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func testLibraries(t *testing.T) Libraries {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate test file")
	}
	root := filepath.Dir(filepath.Dir(file))
	return Prepare(root)
}

func refineSource(t *testing.T, body string) (string, map[string]int) {
	t.Helper()
	src := "package main\n\nimport \"lang/rt\"\n\n" + body + "\nfunc main() {}\n"
	out, counts, err := Source(testLibraries(t), []byte(src))
	if err != nil {
		t.Fatalf("Source failed: %v", err)
	}
	return string(out), counts
}

func TestFastReads(t *testing.T) {
	code, counts := refineSource(t, `
func f(b rt.Bytes, xs rt.List[rt.Int], i rt.Int) rt.Int {
	c := b.At(i).OrElse(rt.Int(0))
	v := xs.Get(c).OrElse(rt.Int(-1))
	return v
}
`)
	if counts["fast-reads"] != 2 {
		t.Fatalf("expected 2 fast-reads, got %d\n%s", counts["fast-reads"], code)
	}
	if !strings.Contains(code, "b.ByteAt(i, rt.Int(0))") || !strings.Contains(code, "xs.GetOr(c, rt.Int(-1))") {
		t.Fatalf("expected ByteAt and GetOr rewrites:\n%s", code)
	}
}

func TestSafeArithGuardedLoop(t *testing.T) {
	code, counts := refineSource(t, `
func sumLoop(n rt.Int, i__ rt.Int, acc__ rt.Int) rt.Int {
	for {
		i := i__
		if i >= n {
			return acc__
		}
		i__, acc__ = i.Add(rt.Int(1)), acc__.Add(i)
		continue
	}
}
`)
	if counts["safe-arith"] == 0 {
		t.Fatalf("expected safe-arith to fire:\n%s", code)
	}
	if !strings.Contains(code, "(i__ + rt.Int(1))") {
		t.Fatalf("expected guarded loop increment to become native `+`:\n%s", code)
	}
	if !strings.Contains(code, "acc__.Add(i__)") {
		t.Fatalf("unguarded accumulator add MUST remain checked:\n%s", code)
	}
}

func TestSafeArithBitmaskAndShift(t *testing.T) {
	code, _ := refineSource(t, `
func bitLookup(bi3b rt.Int, b rt.Int) rt.Int {
	s1 := (b.ShiftLeft(rt.Int(1)) & rt.Int(14))
	c1 := (bi3b.ShiftRight(s1) & rt.Int(3))
	c2 := (bi3b.ShiftRight(rt.Int(2)) & rt.Int(3))
	return c1.Add(c2)
}
`)
	if !strings.Contains(code, "(b << 1)") {
		t.Fatalf("expected constant left shift to lower:\n%s", code)
	}
	if !strings.Contains(code, "bi3b >> uint(s1)") {
		t.Fatalf("expected masked shift [0, 14] to lower:\n%s", code)
	}
	if !strings.Contains(code, "(c1 + c2)") {
		t.Fatalf("expected [0,3]+[0,3] add to lower:\n%s", code)
	}
}

func TestSafeArithPreservesOverflowAndNegativeShift(t *testing.T) {
	code, _ := refineSource(t, `
func unsafeOps(a rt.Int, b rt.Int, u rt.U8) (rt.Int, rt.Int, rt.U8) {
	x := a.Add(rt.Int(1))
	y := a.ShiftLeft(b)
	z := u.Sub(rt.U8(1))
	return x, y, z
}
func constWrap() (rt.U32, rt.Int) {
	return rt.U32(0).SubWrapping(rt.U32(1)), rt.Int(1).ShiftLeft(rt.Int(63))
}
`)
	for _, mustKeep := range []string{"a.Add(rt.Int(1))", "a.ShiftLeft(b)", "u.Sub(rt.U8(1))", "rt.U32(0).SubWrapping(rt.U32(1))", "rt.Int(1).ShiftLeft(rt.Int(63))"} {
		if !strings.Contains(code, mustKeep) {
			t.Fatalf("unsafe/const call %q was wrongly rewritten:\n%s", mustKeep, code)
		}
	}
}

func TestSafeArithByteAtArithmetic(t *testing.T) {
	code, _ := refineSource(t, `
func parseDigit(b rt.Bytes, i rt.Int) rt.Int {
	c := b.At(i).OrElse(rt.Int(0))
	return c.Sub(rt.Int(48)).Mul(rt.Int(10))
}
`)
	if !strings.Contains(code, "((c - rt.Int(48)) * rt.Int(10))") {
		t.Fatalf("expected ByteAt [0,255] arithmetic to lower safely:\n%s", code)
	}
}

func TestWave13BranchlessNestedAccAndByteMapFusion(t *testing.T) {
	code, counts := refineSource(t, `
func xtime(a rt.Int) rt.Int {
	if !((a & rt.Int(0x80)) == rt.Int(0)) {
		return ((a.ShiftLeft(rt.Int(1))) ^ rt.Int(0x11b))
	}
	return a.ShiftLeft(rt.Int(1))
}

func smallHelper(y rt.Int) rt.Int {
	return (y & rt.Int(7))
}

func innerAcc(y__ rt.Int, sum__ rt.Int) rt.Int {
	for {
		if y__ < rt.Int(16) {
			y__, sum__ = y__.Add(rt.Int(1)), sum__.Add(smallHelper(y__))
			continue
		}
		return sum__
	}
}

func outerAcc(x__ rt.Int, sum__ rt.Int) rt.Int {
	for {
		if x__ < rt.Int(10) {
			x__, sum__ = x__.Add(rt.Int(1)), innerAcc(rt.Int(0), sum__)
			continue
		}
		return sum__
	}
}

func wordOr(b rt.Bytes, off rt.Int) rt.U32 {
	return rt.U32(b.Int32At(off).OrElse(rt.Int(0)))
}

func packLittle(v rt.U32, shifts rt.List[rt.Int]) rt.Bytes {
	t4 := make([]rt.Bytes, len(shifts.Items))
	for i, s := range shifts.Items {
		t4[i] = rt.ByteOf(rt.U8(v.ShiftRight(s)))
	}
	return rt.JoinBytes(rt.ListOf(t4...))
}

func run(b rt.Bytes, v rt.U32) (rt.Int, rt.Int, rt.U32, rt.Bytes) {
	return xtime(rt.Int(0x85)), outerAcc(rt.Int(0), rt.Int(0)), wordOr(b, rt.Int(0)), packLittle(v, rt.ListOf[rt.Int](rt.Int(0), rt.Int(8)))
}
`)
	if counts["branchless"] == 0 || !strings.Contains(code, "uint64(a)>>7") {
		t.Fatalf("expected branchless xtime lowering, counts=%v\n%s", counts, code)
	}
	if strings.Contains(code, "sum__.Add(") {
		t.Fatalf("expected nested 2D loop accumulator sum__.Add to lower to native +:\n%s", code)
	}
	if !strings.Contains(code, "b.Int32AtOr(off, rt.Int(0))") {
		t.Fatalf("expected Int32At().OrElse() -> Int32AtOr:\n%s", code)
	}
	if !strings.Contains(code, "jb__stk") || strings.Contains(code, "make([]rt.Bytes") {
		t.Fatalf("expected JoinBytes(ListOf(make([]rt.Bytes))) fused to stack byte buffer:\n%s", code)
	}
}
