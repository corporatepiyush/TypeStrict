package refine

import (
	"strings"
	"testing"
)

func TestWave10FreshSeedGlobalsAndPropagateCopies(t *testing.T) {
	src := `package main

import "lang/rt"

var zeroBlock rt.List[rt.U64]
var mutatedGlobal rt.List[rt.U64]

func load16(ctx__ rt.Env, w__ rt.List[rt.U64], i__ rt.Int) rt.List[rt.U64] {
	for {
		w := w__
		if i__ < rt.Int(16) {
			w__ = w__.Set(i__, rt.U64(i__))
			i__ = i__.Add(rt.Int(1))
			continue
		}
		return w
	}
}

func compress(ctx__ rt.Env, w__ rt.List[rt.U64], c__ rt.Int) rt.U64 {
	for {
		if c__ < rt.Int(32) {
			slot := c__ & rt.Int(15)
			w__ = w__.Set(slot, w__.At(slot)+rt.U64(1))
			c__ = c__.Add(rt.Int(1))
			continue
		}
		return w__.At(rt.Int(0))
	}
}

func run(ctx__ rt.Env) (rt.U64, rt.U64) {
	a := compress(ctx__, load16(ctx__, zeroBlock, rt.Int(0)), rt.Int(0))
	// Negative: mutatedGlobal is assigned twice so MUST NOT be substituted as a constant seed.
	mutatedGlobal = rt.Filled[rt.U64](rt.Int(16), rt.U64(1))
	b := compress(ctx__, load16(ctx__, mutatedGlobal, rt.Int(0)), rt.Int(0))
	return a, b
}

func main() {
	rt.Run(rt.IO[rt.Unit](func(ctx__ rt.Env) (rt.Unit, any) {
		zeroBlock = rt.Filled[rt.U64](rt.Int(16), rt.U64(0))
		mutatedGlobal = rt.Filled[rt.U64](rt.Int(16), rt.U64(0))
		_, _ = run(ctx__)
		return rt.Unit{}, nil
	}))
}
`
	out, counts, err := Source(testLibraries(t), []byte(src))
	if err != nil {
		t.Fatalf("Source failed: %v", err)
	}
	got := string(out)
	if counts["fresh-seeds"] != 1 {
		t.Fatalf("expected exactly 1 fresh-seed substitution (zeroBlock only, not mutatedGlobal), counts=%v\n%s", counts, got)
	}
	// Control-flow-aware propagateCopies eliminates `w := w__` in load16.
	loadIdx := strings.Index(got, "func load16")
	compIdx := strings.Index(got, "func compress")
	if loadIdx < 0 || compIdx < 0 || strings.Contains(got[loadIdx:compIdx], "w := w__") {
		t.Fatalf("expected `w := w__` eliminated in load16:\n%s", got)
	}
	// `zeroBlock` call site should receive fresh Filled (promoted to stackFilled new([16]rt.U64)).
	if !strings.Contains(got, "new([16]rt.U64)") {
		t.Fatalf("expected stackFilled new([16]rt.U64) for zeroBlock seed:\n%s", got)
	}
}

func TestWave10RecordSpreadAndResultOwnership(t *testing.T) {
	src := `package main

import "lang/rt"

type Msg struct {
	Tag     rt.Int
	Samples rt.List[rt.Int]
}

type Step struct {
	M    Msg
	Next rt.Int
}

var emptyMsg Msg

func decodeLoop(ctx__ rt.Env, n__ rt.Int, acc__ rt.List[rt.Int]) rt.Result[rt.List[rt.Int]] {
	for {
		if n__ <= rt.Int(0) {
			return rt.Ok[rt.List[rt.Int]](acc__)
		}
		n__, acc__ = n__.Sub(rt.Int(1)), acc__.Append(n__)
		continue
	}
}

func stepField(ctx__ rt.Env, m Msg, k rt.Int) rt.Result[Step] {
	if k == rt.Int(1) {
		return func() rt.Result[Step] {
			r := decodeLoop(ctx__, rt.Int(4), m.Samples)
			if r.IsErr {
				return rt.Err[Step](r.Err)
			}
			v := r.Value
			return rt.Ok[Step](Step{M: func(w Msg, s rt.List[rt.Int]) Msg {
				w.Samples = s
				return w
			}(m, v), Next: k})
		}()
	}
	return rt.Ok[Step](Step{M: m, Next: k})
}

func decodeAll(ctx__ rt.Env, rounds__ rt.Int, m__ Msg) rt.Result[Msg] {
	for {
		if rounds__ <= rt.Int(0) {
			return rt.Ok[Msg](m__)
		}
		st := stepField(ctx__, m__, rt.Int(1))
		if st.IsErr {
			return rt.Err[Msg](st.Err)
		}
		rounds__, m__ = rounds__.Sub(rt.Int(1)), st.Value.M
		continue
	}
}

// Negative soundness test: old m.Samples IS read after append; MUST NOT become AppendOwned!
func keepBoth(ctx__ rt.Env, m Msg) (rt.List[rt.Int], rt.List[rt.Int]) {
	r := m.Samples.Append(rt.Int(99))
	return m.Samples, r
}

func main() {
	rt.Run(rt.IO[rt.Unit](func(ctx__ rt.Env) (rt.Unit, any) {
		emptyMsg = Msg{Tag: rt.Int(0), Samples: rt.ListOf[rt.Int]()}
		res := decodeAll(ctx__, rt.Int(3), emptyMsg)
		if !res.IsErr {
			_, _ = keepBoth(ctx__, res.Value)
		}
		return rt.Unit{}, nil
	}))
}
`
	out, counts, err := Source(testLibraries(t), []byte(src))
	if err != nil {
		t.Fatalf("Source failed: %v", err)
	}
	got := string(out)
	if !strings.Contains(got, "acc__.AppendOwned(n__)") {
		t.Fatalf("expected decodeLoop to unlock AppendOwned through Result[Step] + struct-setter IIFE + emptyMsg seed, counts=%v\n%s", counts, got)
	}
	kbIdx := strings.Index(got, "func keepBoth")
	if kbIdx < 0 || strings.Contains(got[kbIdx:kbIdx+200], "AppendOwned") {
		t.Fatalf("negative soundness violation: keepBoth reads m.Samples after Append, MUST NOT use AppendOwned:\n%s", got)
	}
}

func TestWave10FastBytesSha256ConcatAndRecursiveCluster(t *testing.T) {
	code, counts := refineSource(t, `
func word64be(ctx__ rt.Env, w rt.U64) rt.Bytes {
	return rt.Word32be(rt.U32(w >> 32)).Concat(rt.Word32be(rt.U32(w)))
}

func packTwo64(ctx__ rt.Env, a, b rt.U64) rt.Bytes {
	return rt.JoinBytes(rt.ListOf[rt.Bytes](word64be(ctx__, a), word64be(ctx__, b)))
}

func hashChecks(ctx__ rt.Env, a, b, c rt.Bytes) (rt.Bytes, rt.Bytes, rt.Bytes) {
	h2 := rt.Sha256(a.Concat(b))
	h3 := rt.Sha256(rt.JoinBytes(rt.ListOf[rt.Bytes](a, b, c)))
	p2 := rt.PackBytes(rt.ListOf[rt.U8](rt.U8(1), rt.U8(2)))
	return h2, h3, p2
}

// Recursive List[Bytes] DPS cluster -> single *rt.Builder!
func encItems(ctx__ rt.Env, xs__ rt.List[rt.U8], i__ rt.Int, acc__ rt.List[rt.Bytes]) rt.List[rt.Bytes] {
	for {
		acc := acc__
		if i__ < xs__.Len() {
			i__, acc__ = i__.Add(rt.Int(1)), encOne(ctx__, xs__.At(i__), acc)
			continue
		}
		return acc
	}
}

func encOne(ctx__ rt.Env, v rt.U8, acc rt.List[rt.Bytes]) rt.List[rt.Bytes] {
	if v == rt.U8(0) {
		return acc.AppendOwned(rt.ByteOf(rt.U8(0)))
	}
	return encItems(ctx__, rt.ListOf[rt.U8](rt.U8(0)), rt.Int(0), acc.AppendOwned(rt.ByteOf(v)))
}

func encodeDoc(ctx__ rt.Env, v rt.U8) rt.Bytes {
	return rt.JoinBytes(encOne(ctx__, v, rt.ListOf[rt.Bytes]()))
}

// Negative: external caller inspects returned List[Bytes] directly -> MUST NOT sink to void!
func encEscaped(ctx__ rt.Env, v rt.U8, acc rt.List[rt.Bytes]) rt.List[rt.Bytes] {
	return acc.AppendOwned(rt.ByteOf(v))
}

func inspectChunks(ctx__ rt.Env, v rt.U8) rt.Int {
	return encEscaped(ctx__, v, rt.ListOf[rt.Bytes]()).Len()
}
`)
	for _, want := range []string{
		"bb__.WriteWord32be(",
		"rt.Sha256Concat2(a, b)",
		"rt.Sha256Concat3(a, b, c)",
		"rt.Bytes2(rt.U8(1), rt.U8(2))",
		"acc__ *rt.Builder",
		"acc *rt.Builder",
		"acc.AddU8(rt.U8(0))",
	} {
		if !strings.Contains(code, want) {
			t.Fatalf("expected %q in Wave 10 refined output (counts=%v):\n%s", want, counts, code)
		}
	}
	if !strings.Contains(code, "func encEscaped(ctx__ rt.Env, v rt.U8, acc rt.List[rt.Bytes]) rt.List[rt.Bytes]") {
		t.Fatalf("negative test: encEscaped's result is inspected by .Len() and MUST NOT sink to *rt.Builder:\n%s", code)
	}
}
