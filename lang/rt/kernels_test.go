package rt

import (
	"crypto/hmac"
	"crypto/sha256"
	"math"
	"strings"
	"testing"
)

func TestVectorComputeKernelsExact(t *testing.T) {
	a := ListOf[float64](1.5, -2.0, 3.25, 4.0, -5.5, 6.0, 7.25)
	b := ListOf[float64](2.0, 3.0, -1.5, 0.5, 2.5, -4.0, 1.0)
	c := ListOf[float64](0.5, 1.25, 2.0, -3.0, 4.0, 1.5, -2.0)
	d := ListOf[float64](-1.0, 2.0, 3.0, 4.0, -0.5, 2.5, 1.5)

	add := AddFloats(a, b)
	sub := SubFloats(a, b)
	mul := MulFloats(a, b)
	div := DivFloats(a, b)
	ma := MulAddFloats(a, b, c, d)
	ms := MulSubFloats(a, b, c, d)
	for i := range a.Items {
		if add.Items[i] != a.Items[i]+b.Items[i] {
			t.Fatalf("AddFloats[%d] mismatch", i)
		}
		if sub.Items[i] != a.Items[i]-b.Items[i] {
			t.Fatalf("SubFloats[%d] mismatch", i)
		}
		if mul.Items[i] != a.Items[i]*b.Items[i] {
			t.Fatalf("MulFloats[%d] mismatch", i)
		}
		if div.Items[i] != Quotient(a.Items[i], b.Items[i]) {
			t.Fatalf("DivFloats[%d] mismatch", i)
		}
		wantMA := float64(a.Items[i]*b.Items[i]) + float64(c.Items[i]*d.Items[i])
		if ma.Items[i] != wantMA {
			t.Fatalf("MulAddFloats[%d]=%v want %v", i, ma.Items[i], wantMA)
		}
		wantMS := float64(a.Items[i]*b.Items[i]) - float64(c.Items[i]*d.Items[i])
		if ms.Items[i] != wantMS {
			t.Fatalf("MulSubFloats[%d]=%v want %v", i, ms.Items[i], wantMS)
		}
	}
	if got, want := SumMul3Floats(a, b, c), SumFloats(MulFloats(MulFloats(a, b), c)); got != want {
		t.Fatalf("SumMul3Floats=%v want %v", got, want)
	}
	if got, want := MeanMul3Floats(a, b, c).OrElse(0), Mean(MulFloats(MulFloats(a, b), c)).OrElse(0); got != want {
		t.Fatalf("MeanMul3Floats=%v want %v", got, want)
	}
	if got, want := SumMagSqFloats(a, b), SumFloats(MulAddFloats(a, a, b, b)); got != want {
		t.Fatalf("SumMagSqFloats=%v want %v", got, want)
	}
	if got, want := SumSqDiffFloats(a, b), DotFloats(sub, sub); got != want {
		t.Fatalf("SumSqDiffFloats=%v want %v", got, want)
	}
	if got, want := MaxAbsDiffFloats(a, b).OrElse(0), 10.0; got != want {
		t.Fatalf("MaxAbsDiffFloats=%v want %v", got, want)
	}
	if MaxAbsDiffFloats(ListOf[float64](), ListOf[float64]()).Some {
		t.Fatalf("MaxAbsDiffFloats(empty) must be None")
	}

	ia := ListOf[Int](10, -20, 30, 40, 50)
	ib := ListOf[Int](1, 2, 3, 4, 5)
	if got := AddInts(ia, ib); got.Items[0] != 11 || got.Items[1] != -18 {
		t.Fatalf("AddInts mismatch: %v", got.Items)
	}
	if got := SubInts(ia, ib); got.Items[0] != 9 || got.Items[1] != -22 {
		t.Fatalf("SubInts mismatch: %v", got.Items)
	}
	if got := MulInts(ia, ib); got.Items[0] != 10 || got.Items[4] != 250 {
		t.Fatalf("MulInts mismatch: %v", got.Items)
	}
}

func TestGridMulMicroKernelMatchesNaive(t *testing.T) {
	// Test non-multiple-of-4 dimensions (11x13 * 13x9) and larger 64x64 to exercise both main 4x4 and tail loops.
	for _, dims := range [][3]int{{11, 13, 9}, {32, 32, 32}, {65, 67, 63}} {
		r, k, c := dims[0], dims[1], dims[2]
		a := GridOf(float64(r), float64(k), func(i, j Int) float64 { return float64((i*7+j*3)%19) * 0.25 })
		b := GridOf(float64(k), float64(c), func(i, j Int) float64 { return float64((i*5+j*11)%17) * 0.125 })
		got := a.Mul(b)
		for i := 0; i < r; i++ {
			for j := 0; j < c; j++ {
				want := 0.0
				for p := 0; p < k; p++ {
					want += a.v[i*k+p] * b.v[p*c+j]
				}
				if diff := math.Abs(got.v[i*c+j] - want); diff > 1e-10 {
					t.Fatalf("GridMul(%dx%dx%d) [%d,%d]=%v want %v (diff=%v)", r, k, c, i, j, got.v[i*c+j], want, diff)
				}
			}
		}
	}
}

func TestPullStreamReusableAndExact(t *testing.T) {
	s := CountFrom(1).
		Filter(func(n Int) bool { return n%2 == 1 }, 5).
		Zip(Iterate(Int(10), func(x Int) Int { return x + 10 }), func(a, b Int) Int { return a + b }).
		Scan(Int(0), func(acc, v Int) Int { return acc + v }).
		Take(4)
	// Stream must be reusable across multiple terminals without shared cursor mutation.
	l1 := s.ToList()
	l2 := s.ToList()
	want := []Int{11, 34, 69, 116}
	if len(l1.Items) != 4 || len(l2.Items) != 4 {
		t.Fatalf("Stream.ToList len=%d,%d want 4", len(l1.Items), len(l2.Items))
	}
	for i := range want {
		if l1.Items[i] != want[i] || l2.Items[i] != want[i] {
			t.Fatalf("Stream[%d] = %d,%d want %d", i, l1.Items[i], l2.Items[i], want[i])
		}
	}
	if got := s.Fold(Int(0), func(acc, x Int) Int { return acc + x }); got != 230 {
		t.Fatalf("Stream.Fold = %d want 230", got)
	}
}

func TestDatalogHashJoinAndFixpoint(t *testing.T) {
	type edge struct{ a, b Int }
	ordEdge := Ord[edge]{Compare: func(x, y edge) Ordering {
		if x.a != y.a {
			if x.a < y.a {
				return Less{}
			}
			return Greater{}
		}
		if x.b < y.b {
			return Less{}
		}
		if x.b > y.b {
			return Greater{}
		}
		return Equal{}
	}}
	edges := ListOf(edge{1, 2}, edge{2, 3}, edge{3, 4}, edge{2, 5}, edge{5, 4})
	reach := Fixpoint(ordEdge, edges, func(_, fresh List[edge]) List[edge] {
		return JoinOn(IntOrd, fresh, edges, func(e edge) Int { return e.b }, func(e edge) Int { return e.a }, func(p, e edge) edge {
			return edge{p.a, e.b}
		})
	})
	if len(reach.Items) != 9 {
		t.Fatalf("Fixpoint reach len=%d want 9: %v", len(reach.Items), reach.Items)
	}
	// Verify JoinOn preserves ascending right-side order on duplicate keys.
	joined := JoinOn(TextOrd, ListOf("k"), ListOf(edge{1, 10}, edge{2, 20}, edge{3, 30}),
		func(s string) string { return s }, func(edge) string { return "k" },
		func(_ string, e edge) Int { return e.b })
	if len(joined.Items) != 3 || joined.Items[0] != 10 || joined.Items[1] != 20 || joined.Items[2] != 30 {
		t.Fatalf("JoinOn string order mismatch: %v", joined.Items)
	}
}

func TestBytesXorAndZeroCopyHashes(t *testing.T) {
	// Test >8 byte (word loop) + odd tail bytes for Bytes.Xor.
	a := Utf8("0123456789abcdefXYZ")
	b := Utf8("fedcba9876543210abc")
	x := a.Xor(b)
	if !x.Xor(b).Equals(a) {
		t.Fatalf("Bytes.Xor round-trip failed")
	}
	if !NoBytes.Xor(NoBytes).Equals(NoBytes) {
		t.Fatalf("NoBytes.Xor failed")
	}
	if got := Sha256(Utf8("abc")).Hex(); got != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Fatalf("Sha256(abc) = %s", got)
	}
	if got := HmacSha256(Utf8("key"), Utf8("The quick brown fox jumps over the lazy dog")).Hex(); got != "f7bc83f430538424b13298e6aa6fb143ef4d59a14946175997479dbc2d1a3cd8" {
		t.Fatalf("HmacSha256 mismatch: %s", got)
	}
}

func TestStackHmacSha256AndConcatParity(t *testing.T) {
	// Verify stack fast path (<= 448/512B) AND sha256Pool path (> 512B) + >64B key hashing.
	keys := []string{"", "short", strings.Repeat("k", 64), strings.Repeat("K", 130)}
	msgs := []string{"", "abc", strings.Repeat("m", 448), strings.Repeat("M", 449), strings.Repeat("Z", 2048)}
	for _, k := range keys {
		for _, m := range msgs {
			mac := hmac.New(sha256.New, []byte(k))
			mac.Write([]byte(m))
			want := Bytes{string(mac.Sum(nil))}.Hex()
			got := HmacSha256(Utf8(k), Utf8(m)).Hex()
			if got != want {
				t.Fatalf("HmacSha256(lenK=%d, lenM=%d) = %s want %s", len(k), len(m), got, want)
			}
		}
	}
	// Sha256Concat2 / Sha256Concat3 exact parity (stack + pooled paths).
	for _, sz := range []int{0, 17, 256, 600} {
		a := Utf8(strings.Repeat("a", sz))
		b := Utf8(strings.Repeat("b", sz+3))
		c := Utf8(strings.Repeat("c", sz+5))
		if got, want := Sha256Concat2(a, b).Hex(), Sha256(a.Concat(b)).Hex(); got != want {
			t.Fatalf("Sha256Concat2(sz=%d) = %s want %s", sz, got, want)
		}
		if got, want := Sha256Concat3(a, b, c).Hex(), Sha256(a.Concat(b).Concat(c)).Hex(); got != want {
			t.Fatalf("Sha256Concat3(sz=%d) = %s want %s", sz, got, want)
		}
	}
	if got := Bytes2(0x12, 0x34).Hex(); got != "1234" {
		t.Fatalf("Bytes2 = %s", got)
	}
	if got := Bytes3(0x12, 0x34, 0x56).Hex(); got != "123456" {
		t.Fatalf("Bytes3 = %s", got)
	}
	if got := Bytes4(0xde, 0xad, 0xbe, 0xef).Hex(); got != "deadbeef" {
		t.Fatalf("Bytes4 = %s", got)
	}
}
