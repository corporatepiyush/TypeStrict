package main

import (
	"bytes"
	"fmt"
	"math/bits"
)

// Tom Wu's jsbn base-2^28 multi-limb BigInteger, Montgomery reduction,
// sliding-window modPow, Arcfour PRNG, PKCS#1 v1.5 RSA encrypt & CRT decrypt.

const (
	biDB = 28
	biDM = (1 << biDB) - 1
	biDV = 1 << biDB
	biFP = 52
	biFV = float64(uint64(1) << biFP)
	biF1 = biFP - biDB
	biF2 = 2*biDB - biFP
)

type bigInt struct {
	d []uint32
	t int
	s int32 // 0 or -1
}

var (
	bnZero = &bigInt{}
	bnOne  = &bigInt{d: []uint32{1}, t: 1}
)

func newBigInt(capLimbs int) *bigInt {
	return &bigInt{d: make([]uint32, capLimbs)}
}

func (a *bigInt) ensure(n int) {
	if len(a.d) < n {
		nd := make([]uint32, n)
		copy(nd, a.d[:a.t])
		a.d = nd
	}
}

func (a *bigInt) clamp() {
	c := uint32(a.s) & biDM
	for a.t > 0 && a.d[a.t-1] == c {
		a.t--
	}
}

func (a *bigInt) copyTo(r *bigInt) {
	if a == r {
		return
	}
	r.ensure(a.t)
	copy(r.d[:a.t], a.d[:a.t])
	r.t = a.t
	r.s = a.s
}

func (a *bigInt) fromInt(x int32) {
	a.t = 1
	if x < 0 {
		a.s = -1
	} else {
		a.s = 0
	}
	if x > 0 {
		a.ensure(1)
		a.d[0] = uint32(x)
	} else if x < -1 {
		a.ensure(1)
		a.d[0] = uint32(x + biDV)
	} else {
		a.t = 0
	}
}

func nbits(x uint32) int {
	if x == 0 {
		return 1
	}
	return bits.Len32(x)
}

func (a *bigInt) bitLength() int {
	if a.t <= 0 {
		return 0
	}
	return biDB*(a.t-1) + nbits(a.d[a.t-1]^(uint32(a.s)&biDM))
}

func (a *bigInt) isEven() bool {
	if a.t > 0 {
		return (a.d[0] & 1) == 0
	}
	return a.s == 0
}

func (a *bigInt) compareTo(b *bigInt) int {
	if a.s != b.s {
		if a.s < b.s {
			return -1
		}
		return 1
	}
	if a.t != b.t {
		return a.t - b.t
	}
	for i := a.t - 1; i >= 0; i-- {
		if a.d[i] != b.d[i] {
			if a.d[i] < b.d[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func hexVal(ch byte) int {
	switch {
	case ch >= '0' && ch <= '9':
		return int(ch - '0')
	case ch >= 'a' && ch <= 'f':
		return int(ch - 'a' + 10)
	case ch >= 'A' && ch <= 'F':
		return int(ch - 'A' + 10)
	default:
		return -1
	}
}

func fromHex(s string) *bigInt {
	r := newBigInt((len(s) + 6) / 7)
	sh := uint(0)
	for i := len(s) - 1; i >= 0; i-- {
		x := hexVal(s[i])
		if x < 0 {
			continue
		}
		if sh == 0 {
			r.d[r.t] = uint32(x)
			r.t++
		} else {
			r.d[r.t-1] |= uint32(x) << sh
		}
		sh += 4
		if sh >= biDB {
			sh -= biDB
		}
	}
	r.clamp()
	return r
}

func fromBytes(ba []byte) *bigInt {
	r := newBigInt((len(ba)*8+27)/28 + 1)
	sh := uint(0)
	for i := len(ba) - 1; i >= 0; i-- {
		x := uint32(ba[i])
		if sh == 0 {
			r.d[r.t] = x
			r.t++
		} else if sh+8 > biDB {
			rem := biDB - sh
			r.d[r.t-1] |= (x & ((uint32(1) << rem) - 1)) << sh
			r.d[r.t] = x >> rem
			r.t++
		} else {
			r.d[r.t-1] |= x << sh
		}
		sh += 8
		if sh >= biDB {
			sh -= biDB
		}
	}
	r.clamp()
	return r
}

const hexChars = "0123456789abcdef"

func (a *bigInt) toHex() string {
	if a.t <= 0 {
		return "0"
	}
	buf := make([]byte, 0, a.t*7)
	started := false
	for i := a.t - 1; i >= 0; i-- {
		limb := a.d[i]
		for k := uint(24); ; k -= 4 {
			nib := (limb >> k) & 0xf
			if nib > 0 {
				started = true
			}
			if started {
				buf = append(buf, hexChars[nib])
			}
			if k == 0 {
				break
			}
		}
	}
	if !started {
		return "0"
	}
	return string(buf)
}

func (a *bigInt) toBytes(out []byte) []byte {
	bl := a.bitLength()
	if bl == 0 {
		return out[:0]
	}
	nb := (bl + 7) >> 3
	if cap(out) < nb {
		out = make([]byte, nb)
	} else {
		out = out[:nb]
	}
	for idx := 0; idx < nb; idx++ {
		bitPos := (nb - 1 - idx) * 8
		li := bitPos / 28
		bo := uint(bitPos % 28)
		v := a.d[li] >> bo
		if bo > 20 && li+1 < a.t {
			v |= a.d[li+1] << (28 - bo)
		}
		out[idx] = byte(v)
	}
	return out
}

func (a *bigInt) dlShiftTo(n int, r *bigInt) {
	rt := a.t + n
	r.ensure(rt)
	copy(r.d[n:rt], a.d[:a.t])
	clear(r.d[:n])
	r.t = rt
	r.s = a.s
}

func (a *bigInt) drShiftTo(n int, r *bigInt) {
	if n >= a.t {
		r.t = 0
		r.s = a.s
		return
	}
	rt := a.t - n
	r.ensure(rt)
	copy(r.d[:rt], a.d[n:a.t])
	r.t = rt
	r.s = a.s
}

func (a *bigInt) lShiftTo(n int, r *bigInt) {
	bs := uint(n % biDB)
	ds := n / biDB
	if bs == 0 {
		a.dlShiftTo(ds, r)
		return
	}
	cbs := biDB - bs
	bm := (uint32(1) << cbs) - 1
	rt := a.t + ds + 1
	at := a.t
	as := a.s
	r.ensure(rt)
	c := (uint32(as) << bs) & biDM
	for i := at - 1; i >= 0; i-- {
		ai := a.d[i]
		r.d[i+ds+1] = (ai >> cbs) | c
		c = (ai & bm) << bs
	}
	clear(r.d[:ds])
	r.d[ds] = c
	r.t = rt
	r.s = as
	r.clamp()
}

func (a *bigInt) rShiftTo(n int, r *bigInt) {
	as := a.s
	at := a.t
	r.s = as
	ds := n / biDB
	if ds >= at {
		r.t = 0
		return
	}
	bs := uint(n % biDB)
	if bs == 0 {
		a.drShiftTo(ds, r)
		return
	}
	cbs := biDB - bs
	bm := (uint32(1) << bs) - 1
	rt := at - ds
	r.ensure(rt)
	r.d[0] = a.d[ds] >> bs
	for i := ds + 1; i < at; i++ {
		ai := a.d[i]
		r.d[i-ds-1] |= (ai & bm) << cbs
		r.d[i-ds] = ai >> bs
	}
	r.d[rt-1] |= (uint32(as) & bm) << cbs
	r.t = rt
	r.clamp()
}

func (a *bigInt) addTo(b, r *bigInt) {
	at, bt := a.t, b.t
	as, bs := a.s, b.s
	maxT := at
	if bt > maxT {
		maxT = bt
	}
	r.ensure(maxT + 1)
	i := 0
	var c int64
	m := at
	if bt < m {
		m = bt
	}
	for i < m {
		c += int64(a.d[i]) + int64(b.d[i])
		r.d[i] = uint32(c & biDM)
		c >>= biDB
		i++
	}
	if bt < at {
		c += int64(bs)
		for i < at {
			c += int64(a.d[i])
			r.d[i] = uint32(c & biDM)
			c >>= biDB
			i++
		}
		c += int64(as)
	} else {
		c += int64(as)
		for i < bt {
			c += int64(b.d[i])
			r.d[i] = uint32(c & biDM)
			c >>= biDB
			i++
		}
		c += int64(bs)
	}
	if c < 0 {
		r.s = -1
	} else {
		r.s = 0
	}
	if c > 0 {
		r.d[i] = uint32(c)
		i++
	} else if c < -1 {
		r.d[i] = uint32(biDV + c)
		i++
	}
	r.t = i
	r.clamp()
}

func (a *bigInt) subTo(b, r *bigInt) {
	at, bt := a.t, b.t
	as, bs := a.s, b.s
	maxT := at
	if bt > maxT {
		maxT = bt
	}
	r.ensure(maxT + 1)
	i := 0
	var c int64
	m := at
	if bt < m {
		m = bt
	}
	for i < m {
		c += int64(a.d[i]) - int64(b.d[i])
		r.d[i] = uint32(c & biDM)
		c >>= biDB
		i++
	}
	if bt < at {
		c -= int64(bs)
		for i < at {
			c += int64(a.d[i])
			r.d[i] = uint32(c & biDM)
			c >>= biDB
			i++
		}
		c += int64(as)
	} else {
		c += int64(as)
		for i < bt {
			c -= int64(b.d[i])
			r.d[i] = uint32(c & biDM)
			c >>= biDB
			i++
		}
		c -= int64(bs)
	}
	if c < 0 {
		r.s = -1
	} else {
		r.s = 0
	}
	if c < -1 {
		r.d[i] = uint32(biDV + c)
		i++
	} else if c > 0 {
		r.d[i] = uint32(c)
		i++
	}
	r.t = i
	r.clamp()
}

func (a *bigInt) negate() *bigInt {
	r := newBigInt(a.t + 1)
	bnZero.subTo(a, r)
	return r
}

func (a *bigInt) abs() *bigInt {
	if a.s < 0 {
		return a.negate()
	}
	return a
}

// Base-2^28 multiply-accumulate: w[j..j+n-1] += x * a[i..i+n-1] + c.
func am(a []uint32, i int, x uint32, w []uint32, j int, c uint64, n int) uint64 {
	if n <= 0 {
		return c
	}
	as := a[i : i+n]
	ws := w[j : j+n]
	x64 := uint64(x)
	k := 0
	for ; k+3 < n; k += 4 {
		a0, a1, a2, a3 := as[k], as[k+1], as[k+2], as[k+3]
		w0, w1, w2, w3 := ws[k], ws[k+1], ws[k+2], ws[k+3]

		p0 := uint64(a0)*x64 + uint64(w0)
		p1 := uint64(a1)*x64 + uint64(w1)
		p2 := uint64(a2)*x64 + uint64(w2)
		p3 := uint64(a3)*x64 + uint64(w3)

		s0 := p0 + c
		ws[k] = uint32(s0 & biDM)
		s1 := p1 + (s0 >> biDB)
		ws[k+1] = uint32(s1 & biDM)
		s2 := p2 + (s1 >> biDB)
		ws[k+2] = uint32(s2 & biDM)
		s3 := p3 + (s2 >> biDB)
		ws[k+3] = uint32(s3 & biDM)
		c = s3 >> biDB
	}
	for ; k < n; k++ {
		prod := uint64(as[k])*x64 + uint64(ws[k]) + c
		ws[k] = uint32(prod & biDM)
		c = prod >> biDB
	}
	return c
}

func (a *bigInt) multiplyTo(b, r *bigInt) {
	x := a.abs()
	y := b.abs()
	xt, yt := x.t, y.t
	rt := xt + yt
	r.ensure(rt)
	clear(r.d[:rt])
	for i := 0; i < yt; i++ {
		r.d[i+xt] = uint32(am(x.d, 0, y.d[i], r.d, i, 0, xt))
	}
	r.t = rt
	r.s = 0
	r.clamp()
	if a.s != b.s {
		bnZero.subTo(r, r)
	}
}

func (a *bigInt) squareTo(r *bigInt) {
	x := a.abs()
	xt := x.t
	rt := 2 * xt
	r.ensure(rt)
	clear(r.d[:rt])
	if xt > 0 {
		xd := x.d[:xt]
		rd := r.d[:rt]
		for i := 0; i < xt-1; i++ {
			xi := uint64(xd[i])
			prod := xi*xi + uint64(rd[2*i])
			rd[2*i] = uint32(prod & biDM)
			c := prod >> biDB
			c = am(xd, i+1, uint32(xi<<1), rd, 2*i+1, c, xt-i-1)
			pos := i + xt
			val := uint64(rd[pos]) + c
			if val >= biDV {
				rd[pos] = uint32(val - biDV)
				rd[pos+1] = 1
			} else {
				rd[pos] = uint32(val)
			}
		}
		lastI := xt - 1
		xi := uint64(xd[lastI])
		prod := xi*xi + uint64(rd[2*lastI])
		rd[2*lastI] = uint32(prod & biDM)
		rd[rt-1] += uint32(prod >> biDB)
	}
	r.t = rt
	r.s = 0
	r.clamp()
}

func compareShifted(r, y []uint32, j, ys int) int {
	for k := ys - 1; k >= 0; k-- {
		rk, yk := r[j+k], y[k]
		if rk != yk {
			if rk < yk {
				return -1
			}
			return 1
		}
	}
	return 0
}

func subShifted(r, y []uint32, j, ys int) {
	var c int64
	for k := 0; k < ys; k++ {
		c += int64(r[j+k]) - int64(y[k])
		r[j+k] = uint32(c & biDM)
		c >>= biDB
	}
	if c != 0 {
		r[j+ys] = uint32(int64(r[j+ys]) + c)
	}
}

func (a *bigInt) divRemTo(m, q, r *bigInt) {
	pm := m.abs()
	if pm.t <= 0 {
		return
	}
	pt := a.abs()
	if pt.t < pm.t {
		if q != nil {
			q.fromInt(0)
		}
		if r != nil {
			a.copyTo(r)
		}
		return
	}
	if r == nil {
		r = newBigInt(pt.t + 2)
	}
	y := newBigInt(pm.t + 2)
	ts, ms := a.s, m.s
	nsh := biDB - nbits(pm.d[pm.t-1])
	if nsh > 0 {
		pm.lShiftTo(nsh, y)
		pt.lShiftTo(nsh, r)
	} else {
		pm.copyTo(y)
		pt.copyTo(r)
	}
	ys := y.t
	y0 := y.d[ys-1]
	if y0 == 0 {
		return
	}
	var y1 uint32
	if ys > 1 {
		y1 = y.d[ys-2] >> biF2
	}
	yt := float64(y0)*float64(1<<biF1) + float64(y1)
	d1 := biFV / yt
	d2 := float64(1<<biF1) / yt
	const e = float64(1 << biF2)

	i := r.t
	j := i - ys
	r.ensure(i + 1)
	r.d[i] = 0
	if compareShifted(r.d, y.d, j, ys) >= 0 {
		r.d[i] = 1
		r.t = i + 1
		subShifted(r.d, y.d, j, ys)
	}

	// y = B^ys - y
	t := newBigInt(ys + 1)
	bnOne.dlShiftTo(ys, t)
	t.subTo(y, y)
	y.ensure(ys)
	for y.t < ys {
		y.d[y.t] = 0
		y.t++
	}

	for j--; j >= 0; j-- {
		i--
		var qd uint32
		if r.d[i] == y0 {
			qd = biDM
		} else {
			qd = uint32(float64(r.d[i])*d1 + (float64(r.d[i-1])+e)*d2)
		}
		r.d[i] += uint32(am(y.d, 0, qd, r.d, j, 0, ys))
		if r.d[i] < qd {
			subShifted(r.d, y.d, j, ys)
			for qd--; r.d[i] < qd; qd-- {
				subShifted(r.d, y.d, j, ys)
			}
		}
	}

	if q != nil {
		r.drShiftTo(ys, q)
		if ts != ms {
			bnZero.subTo(q, q)
		}
	}
	r.t = ys
	r.clamp()
	if nsh > 0 {
		r.rShiftTo(nsh, r)
	}
	if ts < 0 {
		bnZero.subTo(r, r)
	}
}

func (a *bigInt) mod(m *bigInt) *bigInt {
	r := newBigInt(a.t + 2)
	a.abs().divRemTo(m, nil, r)
	if a.s < 0 && r.compareTo(bnZero) > 0 {
		m.subTo(r, r)
	}
	return r
}

func (a *bigInt) invDigit() uint32 {
	if a.t < 1 {
		return 0
	}
	x := uint64(a.d[0])
	if x&1 == 0 {
		return 0
	}
	y := x & 3
	y = (y * (2 - (x&0xf)*y)) & 0xf
	y = (y * (2 - (x&0xff)*y)) & 0xff
	y = (y * (2 - ((x&0xffff)*y)&0xffff)) & 0xffff
	y = (y * (2 - (x*y)&biDM)) & biDM
	if y > 0 {
		return uint32(biDV - y)
	}
	return 0
}

type montgomery struct {
	m   *bigInt
	mp  uint64
	mt2 int
}

func newMontgomery(m *bigInt) montgomery {
	return montgomery{
		m:   m,
		mp:  uint64(m.invDigit()),
		mt2: 2 * m.t,
	}
}

func (z *montgomery) convert(x *bigInt) *bigInt {
	r := newBigInt(x.t + z.m.t + 2)
	x.abs().dlShiftTo(z.m.t, r)
	r.divRemTo(z.m, nil, r)
	if x.s < 0 && r.compareTo(bnZero) > 0 {
		z.m.subTo(r, r)
	}
	return r
}

func (z *montgomery) reduce(x *bigInt) {
	mt := z.m.t
	need := z.mt2 + 2
	x.ensure(need)
	xd := x.d[:need]
	for k := x.t; k < need; k++ {
		xd[k] = 0
	}
	md := z.m.d[:mt]
	mp := z.mp
	for i := 0; i < mt; i++ {
		u0 := uint32((uint64(xd[i]) * mp) & biDM)
		j := i + mt
		val := uint64(xd[j]) + am(md, 0, u0, xd, i, 0, mt)
		if val >= biDV {
			xd[j] = uint32(val - biDV)
			j++
			for {
				v := xd[j] + 1
				if v < biDV {
					xd[j] = v
					break
				}
				xd[j] = v - biDV
				j++
			}
		} else {
			xd[j] = uint32(val)
		}
	}
	copy(xd[:mt+1], xd[mt:z.mt2+1])
	x.t = mt + 1
	x.clamp()
	if x.compareTo(z.m) >= 0 {
		x.subTo(z.m, x)
	}
}

func (z *montgomery) revert(x *bigInt) *bigInt {
	r := newBigInt(z.mt2 + 2)
	x.copyTo(r)
	z.reduce(r)
	return r
}

func (z *montgomery) sqrTo(x, r *bigInt) {
	x.squareTo(r)
	z.reduce(r)
}

func (z *montgomery) mulTo(x, y, r *bigInt) {
	x.multiplyTo(y, r)
	z.reduce(r)
}

func (a *bigInt) modPowInt(e uint32, m *bigInt) *bigInt {
	if e < 1 {
		r := newBigInt(1)
		r.fromInt(1)
		return r
	}
	z := newMontgomery(m)
	g := z.convert(a)
	r := newBigInt(z.mt2 + 2)
	r2 := newBigInt(z.mt2 + 2)
	g.copyTo(r)
	for i := nbits(e) - 2; i >= 0; i-- {
		z.sqrTo(r, r2)
		if e&(uint32(1)<<uint(i)) != 0 {
			z.mulTo(r2, g, r)
		} else {
			r, r2 = r2, r
		}
	}
	return z.revert(r)
}

// Sliding-window k-ary modular exponentiation (HAC 14.85 / Tom Wu bnModPow).
func (a *bigInt) modPow(e, m *bigInt) *bigInt {
	ebits := e.bitLength()
	if ebits <= 0 {
		r := newBigInt(1)
		r.fromInt(1)
		return r
	}
	var k int
	switch {
	case ebits < 18:
		k = 1
	case ebits < 48:
		k = 3
	case ebits < 144:
		k = 4
	case ebits < 768:
		k = 5
	default:
		k = 6
	}
	z := newMontgomery(m)
	k1 := k - 1
	km := (uint32(1) << uint(k)) - 1

	var g [64]*bigInt
	g[1] = z.convert(a)
	if k > 1 {
		g2 := newBigInt(z.mt2 + 2)
		z.sqrTo(g[1], g2)
		for n := uint32(3); n <= km; n += 2 {
			g[n] = newBigInt(z.mt2 + 2)
			z.mulTo(g2, g[n-2], g[n])
		}
	}

	j := e.t - 1
	is1 := true
	r := newBigInt(z.mt2 + 2)
	r.fromInt(1)
	r2 := newBigInt(z.mt2 + 2)
	i := nbits(e.d[j]) - 1
	for j >= 0 {
		var w uint32
		if i >= k1 {
			w = (e.d[j] >> uint(i-k1)) & km
		} else {
			w = (e.d[j] & ((uint32(1) << uint(i+1)) - 1)) << uint(k1-i)
			if j > 0 {
				w |= e.d[j-1] >> uint(biDB+i-k1)
			}
		}
		n := k
		for w&1 == 0 {
			w >>= 1
			n--
		}
		i -= n
		if i < 0 {
			i += biDB
			j--
		}
		if is1 {
			g[w].copyTo(r)
			is1 = false
		} else {
			for n > 1 {
				z.sqrTo(r, r2)
				z.sqrTo(r2, r)
				n -= 2
			}
			if n > 0 {
				z.sqrTo(r, r2)
			} else {
				r, r2 = r2, r
			}
			z.mulTo(r2, g[w], r)
		}
		for j >= 0 && (e.d[j]&(uint32(1)<<uint(i))) == 0 {
			z.sqrTo(r, r2)
			r, r2 = r2, r
			i--
			if i < 0 {
				i = biDB - 1
				j--
			}
		}
	}
	return z.revert(r)
}

// ---- Arcfour (RC4) PRNG with deterministic pool ----
type arcfour struct {
	s [256]byte
	i byte
	j byte
}

func newArcfour(pool []byte) arcfour {
	var a arcfour
	for i := 0; i < 256; i++ {
		a.s[i] = byte(i)
	}
	var j byte
	for i := 0; i < 256; i++ {
		j += a.s[i] + pool[i%len(pool)]
		a.s[i], a.s[j] = a.s[j], a.s[i]
	}
	return a
}

func (a *arcfour) next() byte {
	a.i++
	si := a.s[a.i]
	a.j += si
	sj := a.s[a.j]
	a.s[a.i], a.s[a.j] = sj, si
	return a.s[si+sj]
}

func (a *arcfour) nextNonZero() byte {
	for {
		if b := a.next(); b != 0 {
			return b
		}
	}
}

func makeInitialRng() arcfour {
	var pool [256]byte
	st := uint32(0x12345678)
	for i := 0; i < 256; i += 2 {
		st = st*1664525 + 1013904223
		pool[i] = byte(st >> 16)
		pool[i+1] = byte(st >> 8)
	}
	seedLo := uint32(1122926989487 & 0xffffffff)
	for k := 0; k < 2; k++ {
		off := k * 4
		pool[off] ^= byte(seedLo)
		pool[off+1] ^= byte(seedLo >> 8)
		pool[off+2] ^= byte(seedLo >> 16)
		pool[off+3] ^= byte(seedLo >> 24)
	}
	return newArcfour(pool[:])
}

func pkcs1Pad2(msg []byte, nBytes int, rng *arcfour, ba []byte) *bigInt {
	ba = ba[:nBytes]
	n := nBytes
	for i := len(msg) - 1; i >= 0; i-- {
		n--
		ba[n] = msg[i]
	}
	n--
	ba[n] = 0
	for n > 2 {
		n--
		ba[n] = rng.nextNonZero()
	}
	ba[1] = 2
	ba[0] = 0
	return fromBytes(ba)
}

func pkcs1Unpad2(d *bigInt, nBytes int, scratch []byte) []byte {
	b := d.toBytes(scratch)
	if len(b) != nBytes-1 || b[0] != 2 {
		return nil
	}
	i := 1
	for i < len(b) && b[i] != 0 {
		i++
	}
	if i >= len(b) {
		return nil
	}
	return b[i+1:]
}

type rsaKey struct {
	n      *bigInt
	e      uint32
	p      *bigInt
	q      *bigInt
	dmp1   *bigInt
	dmq1   *bigInt
	coeff  *bigInt
	nBytes int
}

const (
	nHex     = "a5261939975948bb7a58dffe5ff54e65f0498f9175f5a09288810b8975871e99af3b5dd94057b0fc07535f5f97444504fa35169d461d0d30cf0192e307727c065168c788771c561a9400fb49175e9e6aa4e23fe11af69e9412dd23b0cb6684c4c2429bce139e848ab26d0829073351f4acd36074eafd036a5eb83359d2a698d3"
	pHex     = "d090ce58a92c75233a6486cb0a9209bf3583b64f540c76f5294bb97d285eed33aec220bde14b2417951178ac152ceab6da7090905b478195498b352048f15e7d"
	qHex     = "cab575dc652bb66df15a0359609d51d1db184750c00c6698b90ef3465c99655103edbf0d54c56aec0ce3c4d22592338092a126a0cc49f65a4a30d222b411e58f"
	dmp1Hex  = "1a24bca8e273df2f0e47c199bbf678604e7df7215480c77c8db39f49b000ce2cf7500038acfff5433b7d582a01f1826e6f4d42e1c57f5e1fef7b12aabc59fd25"
	dmq1Hex  = "3d06982efbbe47339e1f6d36b1216b8a741d410b0c662f54f7118b27b9a4ec9d914337eb39841d8666f3034408cf94f5b62f11c402fc994fe15a05493150d9fd"
	coeffHex = "3a3e731acd8960b7ff9eb81a7ff93bd1cfa74cbd56987db58b4594fb09c09084db1734c8143f98b602b981aaa9243ca28deb69b5b280ee8dcee0fd2625e53250"
)

func rsaEncrypt(key *rsaKey, msg []byte, rng *arcfour, padBuf []byte) string {
	m := pkcs1Pad2(msg, key.nBytes, rng, padBuf)
	c := m.modPowInt(key.e, key.n)
	h := c.toHex()
	if len(h)&1 != 0 {
		return "0" + h
	}
	return h
}

func rsaDecrypt(key *rsaKey, cipherHex string, scratch []byte) []byte {
	c := fromHex(cipherHex)
	xp := c.mod(key.p).modPow(key.dmp1, key.p)
	xq := c.mod(key.q).modPow(key.dmq1, key.q)
	for xp.compareTo(xq) < 0 {
		xp.addTo(key.p, xp)
	}
	diff := newBigInt(xp.t + 1)
	xp.subTo(xq, diff)
	prod := newBigInt(diff.t + key.coeff.t)
	diff.multiplyTo(key.coeff, prod)
	h := prod.mod(key.p)
	m := newBigInt(h.t + key.q.t + 1)
	h.multiplyTo(key.q, m)
	m.addTo(xq, m)
	return pkcs1Unpad2(m, key.nBytes, scratch)
}

func main() {
	n := fromHex(nHex)
	key := &rsaKey{
		n:      n,
		e:      0x10001,
		p:      fromHex(pHex),
		q:      fromHex(qHex),
		dmp1:   fromHex(dmp1Hex),
		dmq1:   fromHex(dmq1Hex),
		coeff:  fromHex(coeffHex),
		nBytes: (n.bitLength() + 7) >> 3,
	}

	plainBytes := []byte(
		"The quick brown fox jumped over the extremely lazy frog! " +
			"Now is the time for all good men to come to the party.",
	)

	rng := makeInitialRng()
	padBuf := make([]byte, key.nBytes)
	unpadBuf := make([]byte, key.nBytes)

	matched := 0
	var firstPrefix, lastPrefix string
	for iter := 0; iter < 30; iter++ {
		hexStr := rsaEncrypt(key, plainBytes, &rng, padBuf)
		dec := rsaDecrypt(key, hexStr, unpadBuf)
		if dec != nil && bytes.Equal(dec, plainBytes) {
			matched++
		}
		prefix := hexStr[:32]
		if iter == 0 {
			firstPrefix = prefix
		}
		lastPrefix = prefix
	}
	fmt.Println(firstPrefix, lastPrefix, matched, matched == 30)
}
