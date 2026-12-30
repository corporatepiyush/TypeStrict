package refine

import (
	"strings"
	"testing"
)

func TestSafeArithBoundedTripCountAndQuadratic(t *testing.T) {
	code, _ := refineSource(t, `
const limit rt.Int = 4000000

func bitsInByteLoop(ctx__ rt.Env, b__ rt.Int, m__ rt.Int, c__ rt.Int) rt.Int {
	for {
		rt.Check(ctx__)
		b := b__
		m := m__
		c := c__
		if m < rt.Int(0x100) {
			var fc__1 rt.Int
			if (b & m) != rt.Int(0) {
				fc__1 = c.Add(rt.Int(1))
			} else {
				fc__1 = c
			}
			b__, m__, c__ = b, m.ShiftLeft(rt.Int(1)), fc__1
			continue
		}
		return c
	}
}

func mark(ctx__ rt.Env, at__ rt.Int, step__ rt.Int) rt.Int {
	for {
		rt.Check(ctx__)
		if at__ < limit {
			at__ = at__.Add(step__)
			continue
		}
		return at__
	}
}

func sieve(ctx__ rt.Env, p__ rt.Int) rt.Int {
	for {
		rt.Check(ctx__)
		if limit <= p__.Mul(p__) {
			return p__
		} else {
			_ = mark(ctx__, p__.Mul(p__), p__)
			p__ = p__.Add(rt.Int(1))
			continue
		}
	}
}

func stride(xs rt.List[rt.Int], i__ rt.Int) rt.Int {
	for {
		if i__ < xs.Len() {
			i__ = i__.Add(rt.Int(3))
			continue
		}
		return i__
	}
}

func run(ctx__ rt.Env) rt.Int {
	return bitsInByteLoop(ctx__, rt.Int(42), rt.Int(1), rt.Int(0)).Add(sieve(ctx__, rt.Int(2))).Add(stride(rt.ListOf[rt.Int](rt.Int(1)), rt.Int(0)))
}
`)
	if strings.Contains(code, "c.Add(rt.Int(1))") {
		t.Fatalf("expected shift-driven trip count to lower c.Add(1) to native +:\n%s", code)
	}
	if strings.Contains(code, "at__.Add(step__)") {
		t.Fatalf("expected quadratic guard in sieve to lower at__.Add(step__) to native +:\n%s", code)
	}
	if strings.Contains(code, "i__.Add(rt.Int(3))") {
		t.Fatalf("expected maxLenBound to lower i__.Add(3) to native +:\n%s", code)
	}
}

func TestInlineLocalClosuresAndNegative(t *testing.T) {
	code, counts := refineSource(t, `
func decode(b rt.Bytes, i rt.Int) rt.Int {
	var at func(rt.Int) rt.Int
	at = func(k rt.Int) rt.Int {
		return b.At(i.Add(k)).OrElse(rt.Int(0))
	}
	_ = at
	return at(rt.Int(0)) | at(rt.Int(1))
}

func mutatedCapture(x rt.Int) rt.Int {
	var f func() rt.Int
	f = func() rt.Int { return x }
	x = x.Add(rt.Int(1))
	return f()
}
`)
	if counts["inlined-closures"] < 2 {
		t.Fatalf("expected at(0) and at(1) to be inlined, got counts=%v\n%s", counts, code)
	}
	if !strings.Contains(code, "b.ByteAt(") {
		t.Fatalf("expected inlined local closure to expose ByteAt to fastReads:\n%s", code)
	}
	if !strings.Contains(code, "f = func() rt.Int") && !strings.Contains(code, "f := func() rt.Int") {
		t.Fatalf("closure capturing mutated var x MUST NOT be inlined:\n%s", code)
	}
}

func TestFastIndexBCEAndNegative(t *testing.T) {
	code, counts := refineSource(t, `
type Grid struct {
	Data rt.List[float64]
}

func step(x__ rt.List[float64], i__ rt.Int) rt.List[float64] {
	for {
		if i__ >= rt.Int(100) {
			return x__
		}
		v := x__.At(i__) + x__.At(i__.Add(rt.Int(1)))
		x__, i__ = x__.Set(i__, v), i__.Add(rt.Int(1))
		continue
	}
}

func variableLen(xs rt.List[rt.Int], idx rt.Int) rt.Int {
	return xs.At(idx)
}

func run() (float64, rt.Int) {
	g := Grid{Data: rt.Filled(rt.Int(102), float64(1))}
	out := step(g.Data, rt.Int(0))
	// variableLen is called with both empty and non-empty lists -> MUST keep xs.At(idx)
	a := variableLen(rt.ListOf[rt.Int](), rt.Int(5))
	b := variableLen(rt.Filled(rt.Int(10), rt.Int(1)), rt.Int(5))
	return out.At(rt.Int(0)), a.Add(b)
}
`)
	if counts["bce"] < 3 || counts["bce-hint"] == 0 {
		t.Fatalf("expected BCE direct Items indexing and hint in step, got counts=%v\n%s", counts, code)
	}
	if !strings.Contains(code, "x__.Items[i__]") || !strings.Contains(code, "_ = x__.Items[100]") {
		t.Fatalf("expected x__.Items[i__] and loop hint _ = x__.Items[100]:\n%s", code)
	}
	if !strings.Contains(code, "return xs.At(idx)") {
		t.Fatalf("variable-length list MUST keep bounds-checked xs.At(idx):\n%s", code)
	}
}

func TestFastBytesAndSinkListAccumulators(t *testing.T) {
	code, counts := refineSource(t, `
func zeros(ctx__ rt.Env, n rt.Int) rt.Bytes {
	if n <= rt.Int(0) {
		return rt.NoBytes
	} else {
		return rt.ByteOf(rt.U8(0)).Concat(zeros(ctx__, n.Sub(rt.Int(1))))
	}
}

func makeBuf(n rt.Int) rt.Bytes {
	return rt.PackBytes(rt.Generate(n, func(i rt.Int) rt.U8 { return rt.U8(i) }))
}

func fmtLoop(n rt.Int, i__ rt.Int, out__ rt.List[string]) string {
	for {
		out := out__
		if i__ >= n {
			return rt.Join(out, "")
		}
		i__, out__ = i__.Add(rt.Int(1)), out.Append("x")
		continue
	}
}

func nonEmptyCaller(n rt.Int, i__ rt.Int, out__ rt.List[string]) string {
	for {
		out := out__
		if i__ >= n {
			return rt.Join(out, "")
		}
		i__, out__ = i__.Add(rt.Int(1)), out.Append("y")
		continue
	}
}

func enc(data__ rt.Bytes, i__ rt.Int, out__ rt.List[rt.U8]) rt.List[rt.U8] {
	for {
		out := out__
		if i__ < data__.Length() {
			i__, out__ = i__.Add(rt.Int(1)), out.Append(rt.U8(65)).Append(rt.U8(66))
			continue
		}
		return out
	}
}

func run(ctx__ rt.Env) (rt.Bytes, rt.Bytes, string, string, rt.Bytes) {
	return zeros(ctx__, rt.Int(8)),
		makeBuf(rt.Int(4)),
		fmtLoop(rt.Int(5), rt.Int(0), rt.ListOf[string]()),
		nonEmptyCaller(rt.Int(5), rt.Int(0), rt.ListOf[string]("seed")),
		rt.PackBytes(enc(rt.Utf8("abc"), rt.Int(0), rt.ListOf[rt.U8]()))
}
`)
	if counts["fast-bytes"] < 2 {
		t.Fatalf("expected RepeatBytes and GenerateBytes rewrites, got counts=%v\n%s", counts, code)
	}
	if !strings.Contains(code, "rt.RepeatBytes(rt.ByteOf(rt.U8(0)), n)") {
		t.Fatalf("expected zeros to become RepeatBytes:\n%s", code)
	}
	if !strings.Contains(code, "rt.GenerateBytes(n,") {
		t.Fatalf("expected PackBytes(Generate) to become GenerateBytes:\n%s", code)
	}
	if !strings.Contains(code, "var sb__out__ rt.Builder") || !strings.Contains(code, "WriteString(\"x\")") {
		t.Fatalf("expected fmtLoop to sink to rt.Builder:\n%s", code)
	}
	if !strings.Contains(code, "var bb__out__ rt.Builder") || !strings.Contains(code, "AddU8(rt.U8(65))") {
		t.Fatalf("expected enc+PackBytes to sink to rt.Builder:\n%s", code)
	}
	// Negative check: nonEmptyCaller was passed non-empty ["seed"], so it MUST NOT drop out__!
	idx := strings.Index(code, "func nonEmptyCaller")
	end := strings.Index(code[idx:], "\nfunc ")
	if end > 0 && strings.Contains(code[idx:idx+end], "rt.Builder") {
		t.Fatalf("nonEmptyCaller called with non-empty seed MUST NOT sink to empty rt.Builder:\n%s", code[idx:idx+end])
	}
}

func TestWave8SimplifyCondsAndStackFilled(t *testing.T) {
	code, counts := refineSource(t, `
const zeroU32 = rt.U32(0)

func redundant(flag bool, other bool, n rt.Int) rt.Int {
	if flag {
		var a rt.Int
		if flag {
			a = rt.Int(10)
		} else {
			a = rt.Int(20)
		}
		if flag && other {
			return a.Add(n)
		}
		return a
	}
	return rt.Int(0)
}

func mutatedCond(flag bool) rt.Int {
	if flag {
		flag = false
		if flag {
			return rt.Int(1)
		}
	}
	return rt.Int(2)
}

func buffers() (rt.List[rt.U32], rt.List[rt.Int], rt.List[rt.Int]) {
	a := rt.Filled(rt.Int(64), zeroU32)
	b := rt.Filled(rt.Int(512), rt.Int(0))
	c := rt.Filled(rt.Int(16), rt.Int(1))
	return a, b, c
}
`)
	if counts["simplified-conds"] < 2 {
		t.Fatalf("expected redundant inner if and cond&& to simplify, got counts=%v\n%s", counts, code)
	}
	if counts["stack-filled"] != 1 {
		t.Fatalf("expected exactly 1 stack-filled rewrite (64 zeroU32), got counts=%v\n%s", counts, code)
	}
	if !strings.Contains(code, "new([64]rt.U32)[:]") {
		t.Fatalf("expected stack-allocated [64]rt.U32 slice:\n%s", code)
	}
	if !strings.Contains(code, "rt.Filled(rt.Int(512)") || !strings.Contains(code, "rt.Filled(rt.Int(16)") {
		t.Fatalf("large (>256) or non-zero Filled MUST NOT be stack-promoted:\n%s", code)
	}
	// Negative: mutatedCond reassigns `flag = false`, so inner `if flag` must stay!
	mIdx := strings.Index(code, "func mutatedCond")
	mEnd := strings.Index(code[mIdx:], "\nfunc ")
	if mEnd > 0 && strings.Count(code[mIdx:mIdx+mEnd], "if flag") != 2 {
		t.Fatalf("mutatedCond MUST preserve inner `if flag` after reassignment:\n%s", code[mIdx:mIdx+mEnd])
	}
}

func TestWave8FastBytesJoinListOfAndSinkBytesTCO(t *testing.T) {
	code, counts := refineSource(t, `
func zeros(ctx__ rt.Env, n rt.Int) rt.Bytes {
	if n <= rt.Int(0) {
		return rt.NoBytes
	}
	return rt.ByteOf(rt.U8(0)).Concat(zeros(ctx__, n.Sub(rt.Int(1))))
}

func packPad(ctx__ rt.Env, msg rt.Bytes, gap rt.Int, lo rt.U32) rt.Bytes {
	return rt.JoinBytes(rt.ListOf[rt.Bytes](msg, rt.ByteOf(rt.U8(128)), zeros(ctx__, gap), rt.Word32be(lo)))
}

func packWords(a rt.U32, b rt.U32) rt.Bytes {
	return rt.JoinBytes(rt.ListOf[rt.U32](a, b).Map[rt.Bytes](func(x rt.U32) rt.Bytes { return rt.Word32be(x) }))
}

func packFilled(n rt.Int) rt.Bytes {
	return rt.PackBytes(rt.Filled(n, rt.U8(0)))
}

func scanPlain(src__ rt.Bytes, i__ rt.Int, parts__ rt.List[rt.Bytes]) rt.List[rt.Bytes] {
	for {
		parts := parts__
		if i__ >= src__.Length() {
			return parts.Append(src__)
		}
		i__, parts__ = i__.Add(rt.Int(1)), parts.Append(rt.ByteOf(rt.U8(65)))
		continue
	}
}

func scanSeeded(src__ rt.Bytes, i__ rt.Int, parts__ rt.List[rt.Bytes]) rt.List[rt.Bytes] {
	for {
		parts := parts__
		if i__ >= src__.Length() {
			return parts.Append(src__)
		}
		i__, parts__ = i__.Add(rt.Int(1)), parts.Append(rt.ByteOf(rt.U8(66)))
		continue
	}
}

func run(ctx__ rt.Env) (rt.Bytes, rt.Bytes, rt.Bytes, rt.Bytes, rt.Bytes) {
	return packPad(ctx__, rt.Utf8("hi"), rt.Int(4), rt.U32(9)),
		packWords(rt.U32(1), rt.U32(2)),
		packFilled(rt.Int(8)),
		rt.JoinBytes(scanPlain(rt.Utf8("abc"), rt.Int(0), rt.ListOf[rt.Bytes]())),
		rt.JoinBytes(scanSeeded(rt.Utf8("abc"), rt.Int(0), rt.ListOf[rt.Bytes](rt.Utf8("hdr"))))
}
`)
	if counts["fast-bytes"] < 4 {
		t.Fatalf("expected zeros + packPad + packWords + packFilled rewrites, got counts=%v\n%s", counts, code)
	}
	if !strings.Contains(code, "WriteRepeatByte") || !strings.Contains(code, "WriteWord32be") {
		t.Fatalf("expected JoinBytes(ListOf) to sink to WriteRepeatByte/WriteWord32be:\n%s", code)
	}
	if !strings.Contains(code, "rt.RepeatBytes(rt.ByteOf(rt.U8(0)), n)") {
		t.Fatalf("expected PackBytes(Filled) -> RepeatBytes:\n%s", code)
	}
	if !strings.Contains(code, "bb__parts__.Len() == 0") {
		t.Fatalf("expected scanPlain zero-alloc Builder fast path:\n%s", code)
	}
	ssIdx := strings.Index(code, "func scanSeeded")
	ssEnd := strings.Index(code[ssIdx:], "\nfunc ")
	if ssEnd > 0 && strings.Contains(code[ssIdx:ssIdx+ssEnd], "rt.Builder") {
		t.Fatalf("scanSeeded called with non-empty seed MUST NOT sink to empty rt.Builder:\n%s", code[ssIdx:ssIdx+ssEnd])
	}
}

func TestWave8InductiveSiftBCEAndFieldBorrow(t *testing.T) {
	code, counts := refineSource(t, `
type Box struct {
	Items rt.List[rt.Int]
	Count rt.Int
}

func readCount(b Box) rt.Int { return b.Count }
func readItems(b Box) rt.Int { return b.Items.At(rt.Int(0)) }
func readItemsWrap(b Box) rt.Int { return readItems(b) }

func pushSafe(b Box) Box {
	c := readCount(b)
	return Box{Items: b.Items.Append(c), Count: c}
}

func pushShared(b Box) (Box, rt.Int) {
	next := Box{Items: b.Items.Set(rt.Int(0), rt.Int(99)), Count: b.Count}
	return next, readItemsWrap(b)
}

func sift(ctx__ rt.Env, a__ rt.List[rt.Int], i__ rt.Int, size__ rt.Int) rt.List[rt.Int] {
	for {
		left := i__.Mul(rt.Int(2)).Add(rt.Int(1))
		right := left.Add(rt.Int(1))
		var t2 rt.Int
		if left < size__ && a__.At(i__) < a__.At(left) {
			t2 = left
		} else {
			t2 = i__
		}
		var t3 rt.Int
		if right < size__ && a__.At(t2) < a__.At(right) {
			t3 = right
		} else {
			t3 = t2
		}
		if t3 == i__ {
			return a__
		} else {
			a__, i__ = a__.Swap(i__, t3), t3
			continue
		}
	}
}

func run(ctx__ rt.Env) (rt.List[rt.Int], Box, Box, rt.Int) {
	xs := rt.Filled(rt.Int(16), rt.Int(0))
	sorted := sift(ctx__, xs, rt.Int(0), xs.Len())
	b1 := pushSafe(Box{Items: rt.ListOf[rt.Int](rt.Int(1)), Count: rt.Int(2)})
	b2, n := pushShared(Box{Items: rt.ListOf[rt.Int](rt.Int(1)), Count: rt.Int(2)})
	return sorted, b1, b2, n
}
`)
	if counts["bce"] < 4 {
		t.Fatalf("expected all 4 sift reads + swap guard to eliminate bounds checks, got counts=%v\n%s", counts, code)
	}
	sIdx := strings.Index(code, "func sift(")
	sEnd := strings.Index(code[sIdx:], "\nfunc ")
	siftBody := code[sIdx : sIdx+sEnd]
	if strings.Contains(siftBody, ".At(") || strings.Contains(siftBody, ".Mul(") || strings.Contains(siftBody, "uint64(") {
		t.Fatalf("sift should eliminate all .At, .Mul, and swap bounds guards:\n%s", siftBody)
	}
	// Field-accurate borrowing: pushSafe mutates b.Items in place (readCount only reads b.Count),
	// whereas pushShared MUST keep persistent Append because readItems reads b.Items!
	psIdx := strings.Index(code, "func pushSafe(")
	psEnd := strings.Index(code[psIdx:], "\nfunc ")
	if !strings.Contains(code[psIdx:psIdx+psEnd], "AppendOwned") {
		t.Fatalf("expected field-accurate borrowing to unlock AppendOwned in pushSafe:\n%s", code[psIdx:psIdx+psEnd])
	}
	shIdx := strings.Index(code, "func pushShared(")
	shEnd := strings.Index(code[shIdx:], "\nfunc ")
	if strings.Contains(code[shIdx:shIdx+shEnd], "SetOwned") {
		t.Fatalf("pushShared MUST NOT mutate b.Items in place while readItemsWrap reads b.Items:\n%s", code[shIdx:shIdx+shEnd])
	}
}

// TestFastIndexSiblingMutationOrderSoundness guards against Go's evaluation-order rule where
// method calls (like `xs.DropLastOwned()`) execute BEFORE non-call slice indexing (`xs.Items[n-1]`)
// in a multi-value assignment `top, rest = xs.At(n-1), xs.DropLastOwned()` (deltablue regression).
func TestFastIndexSiblingMutationOrderSoundness(t *testing.T) {
	code, _ := refineSource(t, `
func pop(xs rt.List[rt.Int]) (rt.Int, rt.List[rt.Int]) {
	n := xs.Len()
	if n <= rt.Int(0) {
		return rt.Int(0), xs
	}
	var top rt.Int
	var rest rt.List[rt.Int]
	top, rest = xs.At(n.Sub(rt.Int(1))), xs.DropLast()
	return top, rest
}
`)
	if !strings.Contains(code, "xs.At(") {
		t.Fatalf("xs.At(n-1) beside xs.DropLastOwned() MUST stay a method call to preserve Go evaluation order:\n%s", code)
	}
}
