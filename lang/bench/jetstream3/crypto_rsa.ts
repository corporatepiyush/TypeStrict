// JetStream 3.0: Octane/crypto (Tom Wu's jsbn base-2^28 multi-limb BigInteger,
// Montgomery reduction, sliding-window modPow, Arcfour PRNG, PKCS#1 v1.5 RSA encrypt & CRT decrypt).

const biDb: Int = 28;
const biDm: Int = 0xfffffff;
const biDv: Int = 0x10000000;
const biFv: number = 4503599627370496.0;
const biF1Scale: Int = 16777216;
const biF1Float: number = 16777216.0;
const biF2: Int = 4;
const biE: Int = 16;

type BigInt = { readonly d: List<Int>; readonly t: Int; readonly s: Int };

const bnZero: BigInt = { d: list<Int>(), t: 0, s: 0 };
const bnOne: BigInt = { d: list<Int>(1), t: 1, s: 0 };

const clampLoop = (d: List<Int>, t: Int, s: Int, c: Int): BigInt =>
  t > 0 && d.at(t - 1) === c ? clampLoop(d, t - 1, s, c) : { d: d, t: t, s: s };

const clamp = (d: List<Int>, t: Int, s: Int): BigInt =>
  clampLoop(d, t, s, s.and(biDm));

const nbits = (x: Int): Int => {
  const t1 = x.shiftRight(16);
  const x1 = t1 !== 0 ? t1 : x;
  const r1 = t1 !== 0 ? 17 : 1;
  const t2 = x1.shiftRight(8);
  const x2 = t2 !== 0 ? t2 : x1;
  const r2 = t2 !== 0 ? r1 + 8 : r1;
  const t3 = x2.shiftRight(4);
  const x3 = t3 !== 0 ? t3 : x2;
  const r3 = t3 !== 0 ? r2 + 4 : r2;
  const t4 = x3.shiftRight(2);
  const x4 = t4 !== 0 ? t4 : x3;
  const r4 = t4 !== 0 ? r3 + 2 : r3;
  return x4.shiftRight(1) !== 0 ? r4 + 1 : r4;
};

const bitLength = (a: BigInt): Int =>
  a.t <= 0 ? 0 : biDb * (a.t - 1) + nbits(a.d.at(a.t - 1).xor(a.s.and(biDm)));

const isEven = (a: BigInt): boolean =>
  (a.t > 0 ? a.d.at(0).and(1) : a.s) === 0;

const cmpLimbs = (a: List<Int>, b: List<Int>, i: Int): Int => {
  const diff = i >= 0 ? a.at(i) - b.at(i) : 0;
  return i < 0 ? 0 : diff !== 0 ? diff : cmpLimbs(a, b, i - 1);
};

const compareTo = (a: BigInt, b: BigInt): Int => {
  const rs = a.s - b.s;
  const rt = a.t - b.t;
  return rs !== 0 ? rs : rt !== 0 ? rt : cmpLimbs(a.d, b.d, a.t - 1);
};

// ---- Hex & Bytes conversions ----
const hexVal = (ch: Int): Int =>
  ch >= 48 && ch <= 57 ? ch - 48
  : ch >= 97 && ch <= 102 ? ch - 87
  : ch >= 65 && ch <= 70 ? ch - 55
  : -1;

const fromHexLoop = (bs: Bytes, i: Int, d: List<Int>, idx: Int, sh: Int): List<Int> => {
  const v = i >= 0 ? hexVal(bs.at(i).orElse(0)) : -1;
  const nextD = i >= 0 && v >= 0 ? d.set(idx, d.at(idx).or(v.shiftLeft(sh))) : d;
  const nextSh = sh + 4 >= biDb ? 0 : sh + 4;
  const nextIdx = sh + 4 >= biDb ? idx + 1 : idx;
  return i >= 0
    ? (v >= 0 ? fromHexLoop(bs, i - 1, nextD, nextIdx, nextSh) : fromHexLoop(bs, i - 1, d, idx, sh))
    : d;
};

const fromHex = (hexStr: string): BigInt => {
  const bs = utf8(hexStr);
  const cap = (bs.length() + 6) / 7;
  const d = fromHexLoop(bs, bs.length() - 1, filled(cap.natural().orElse(0), 0), 0, 0);
  return clamp(d, cap, 0);
};

type FromBytesState = { readonly d: List<Int>; readonly t: Int; readonly sh: Int };

const fromBytesStep = (x: Int, st: FromBytesState): FromBytesState => {
  const d = st.d;
  const t = st.t;
  const sh = st.sh;
  const rem = biDb - sh;
  const loMask = (1).shiftLeft(rem) - 1;
  return sh === 0
    ? { d: d.set(t, x), t: t + 1, sh: 8 }
    : sh + 8 > biDb
      ? {
          d: d.set(t - 1, d.at(t - 1).or(x.and(loMask).shiftLeft(sh))).set(t, x.shiftRight(rem)),
          t: t + 1,
          sh: sh + 8 - biDb,
        }
      : {
          d: d.set(t - 1, d.at(t - 1).or(x.shiftLeft(sh))),
          t: t,
          sh: sh + 8 >= biDb ? 0 : sh + 8,
        };
};

const fromBytesLoop = (bs: Bytes, i: Int, st: FromBytesState): FromBytesState =>
  i >= 0 ? fromBytesLoop(bs, i - 1, fromBytesStep(bs.at(i).orElse(0).and(0xff), st)) : st;

const fromBytes = (bs: Bytes): BigInt => {
  const cap = (bs.length() * 8 + 27) / 28 + 1;
  const st = fromBytesLoop(bs, bs.length() - 1, { d: filled(cap.natural().orElse(0), 0), t: 0, sh: 0 });
  return clamp(st.d, st.t, 0);
};

const hexAlphabet = utf8("0123456789abcdef");

type HexAcc = { readonly out: List<Byte>; readonly started: boolean };

const toHexLimb = (limb: Int, k: Int, started: boolean, out: List<Byte>): HexAcc => {
  const nib = k >= 0 ? limb.shiftRight(k * 4).and(0xf) : 0;
  const nowStarted = started || nib > 0;
  return k >= 0
    ? toHexLimb(limb, k - 1, nowStarted, nowStarted ? out.append(hexAlphabet.at(nib).orElse(48).toByteWrapping()) : out)
    : { out: out, started: started };
};

const toHexLoop = (a: BigInt, i: Int, started: boolean, out: List<Byte>): List<Byte> => {
  const step = i >= 0 ? toHexLimb(a.d.at(i), 6, started, out) : { out: out, started: started };
  return i >= 0 ? toHexLoop(a, i - 1, step.started, step.out) : out;
};

const toHex = (a: BigInt): string => {
  const bs = toHexLoop(a, a.t - 1, false, list<Byte>());
  return bs.len() === 0 ? "0" : packBytes(bs).text().orElse("0");
};

const extractByteAt = (a: BigInt, bitPos: Int): Byte => {
  const li = bitPos / 28;
  const bo = bitPos % 28;
  const lo = a.d.at(li).shiftRight(bo);
  const hi = bo > 20 && li + 1 < a.t ? a.d.at(li + 1).shiftLeft(28 - bo) : 0;
  return lo.or(hi).and(0xff).toByteWrapping();
};

const toBytes = (a: BigInt): Bytes => {
  const bl = bitLength(a);
  const nb = (bl + 7) / 8;
  return bl === 0
    ? noBytes
    : packBytes(generate(nb.natural().orElse(0), (idx) => extractByteAt(a, (nb - 1 - idx) * 8)));
};

// ---- Shifts ----
const dlShift = (a: BigInt, n: Int): BigInt =>
  n <= 0
    ? a
    : {
        d: generate((a.t + n).natural().orElse(0), (i) => (i < n ? 0 : a.d.at(i - n))),
        t: a.t + n,
        s: a.s,
      };

const drShift = (a: BigInt, n: Int): BigInt =>
  n <= 0
    ? a
    : n >= a.t
      ? { d: list<Int>(), t: 0, s: a.s }
      : {
          d: generate((a.t - n).natural().orElse(0), (i) => a.d.at(i + n)),
          t: a.t - n,
          s: a.s,
        };

const lShiftLoop = (
  a: List<Int>,
  i: Int,
  ds: Int,
  bs: Int,
  cbs: Int,
  bm: Int,
  c: Int,
  r: List<Int>,
): List<Int> => {
  const ai = i >= 0 ? a.at(i) : 0;
  return i >= 0
    ? lShiftLoop(a, i - 1, ds, bs, cbs, bm, ai.and(bm).shiftLeft(bs), r.set(i + ds + 1, ai.shiftRight(cbs).or(c)))
    : r.set(ds, c);
};

const lShift = (a: BigInt, n: Int): BigInt => {
  const ds = n / 28;
  const bs = n % 28;
  const cbs = biDb - bs;
  const bm = (1).shiftLeft(cbs) - 1;
  const c0 = a.s.shiftLeft(bs).and(biDm);
  const len = a.t + ds + 1;
  return bs === 0
    ? dlShift(a, ds)
    : clamp(lShiftLoop(a.d, a.t - 1, ds, bs, cbs, bm, c0, filled(len.natural().orElse(0), 0)), len, a.s);
};

const rShift = (a: BigInt, n: Int): BigInt => {
  const ds = n / 28;
  const bs = n % 28;
  const cbs = biDb - bs;
  const bm = (1).shiftLeft(bs) - 1;
  const nt = a.t - ds;
  return ds >= a.t
    ? { d: list<Int>(), t: 0, s: a.s }
    : bs === 0
      ? drShift(a, ds)
      : clamp(
          generate(nt.natural().orElse(0), (i) => {
            const lo = a.d.at(ds + i).shiftRight(bs);
            const nextLimb = ds + i + 1 < a.t ? a.d.at(ds + i + 1) : a.s;
            return lo.or(nextLimb.and(bm).shiftLeft(cbs));
          }),
          nt,
          a.s,
        );
};

// ---- Add & Sub (exact two's complement excess-limb semantics matching jsbn) ----
const addLoop = (
  a: BigInt,
  b: BigInt,
  aExt: Int,
  bExt: Int,
  i: Int,
  n: Int,
  c: Int,
  r: List<Int>,
): BigInt => {
  const ai = i < a.t ? a.d.at(i) : aExt;
  const bi = i < b.t ? b.d.at(i) : bExt;
  const sum = c + ai + bi;
  const endC = c + a.s + b.s;
  const sFinal = endC < 0 ? -1 : 0;
  return i < n
    ? addLoop(a, b, aExt, bExt, i + 1, n, sum.shiftRight(biDb), r.set(i, sum.and(biDm)))
    : endC > 0
      ? clamp(r.set(i, endC), i + 1, sFinal)
      : endC < -1
        ? clamp(r.set(i, biDv + endC), i + 1, sFinal)
        : clamp(r, i, sFinal);
};

const add = (a: BigInt, b: BigInt): BigInt => {
  const maxT = a.t.max(b.t);
  return addLoop(a, b, a.s.and(biDm), b.s.and(biDm), 0, maxT, 0, filled((maxT + 1).natural().orElse(0), 0));
};

const subLoop = (
  a: BigInt,
  b: BigInt,
  aExt: Int,
  bExt: Int,
  i: Int,
  n: Int,
  c: Int,
  r: List<Int>,
): BigInt => {
  const ai = i < a.t ? a.d.at(i) : aExt;
  const bi = i < b.t ? b.d.at(i) : bExt;
  const diff = c + ai - bi;
  const endC = c + a.s - b.s;
  const sFinal = endC < 0 ? -1 : 0;
  return i < n
    ? subLoop(a, b, aExt, bExt, i + 1, n, diff.shiftRight(biDb), r.set(i, diff.and(biDm)))
    : endC < -1
      ? clamp(r.set(i, biDv + endC), i + 1, sFinal)
      : endC > 0
        ? clamp(r.set(i, endC), i + 1, sFinal)
        : clamp(r, i, sFinal);
};

const sub = (a: BigInt, b: BigInt): BigInt => {
  const maxT = a.t.max(b.t);
  return subLoop(a, b, a.s.and(biDm), b.s.and(biDm), 0, maxT, 0, filled((maxT + 1).natural().orElse(0), 0));
};

const negate = (a: BigInt): BigInt => sub(bnZero, a);
const absBn = (a: BigInt): BigInt => (a.s < 0 ? negate(a) : a);

// ---- am3: Tom Wu's 28-bit split multiply-accumulate ----
type AmRes = { readonly w: List<Int>; readonly c: Int };

const am3Loop = (
  a: List<Int>,
  i: Int,
  xl: Int,
  xh: Int,
  w: List<Int>,
  j: Int,
  c: Int,
  n: Int,
): AmRes => {
  const ai = n > 0 ? a.at(i) : 0;
  const wj = n > 0 ? w.at(j) : 0;
  const l0 = ai.and(0x3fff);
  const h = ai.shiftRight(14);
  const m = xh * l0 + h * xl;
  const l = xl * l0 + m.and(0x3fff).shiftLeft(14) + wj + c;
  const nc = l.shiftRight(28) + m.shiftRight(14) + xh * h;
  return n > 0
    ? am3Loop(a, i + 1, xl, xh, w.set(j, l.and(biDm)), j + 1, nc, n - 1)
    : { w: w, c: c };
};

const am3 = (a: List<Int>, i: Int, x: Int, w: List<Int>, j: Int, c: Int, n: Int): AmRes =>
  am3Loop(a, i, x.and(0x3fff), x.shiftRight(14), w, j, c, n);

// ---- Multiply & Square ----
const mulLoop = (x: BigInt, y: BigInt, i: Int, r: List<Int>): List<Int> => {
  const step = i < y.t ? am3(x.d, 0, y.d.at(i), r, i, 0, x.t) : { w: r, c: 0 };
  return i < y.t ? mulLoop(x, y, i + 1, step.w.set(i + x.t, step.c)) : r;
};

const mul = (a: BigInt, b: BigInt): BigInt => {
  const x = absBn(a);
  const y = absBn(b);
  const rt = x.t + y.t;
  const r = clamp(mulLoop(x, y, 0, filled(rt.natural().orElse(0), 0)), rt, 0);
  return a.s !== b.s ? negate(r) : r;
};

const sqrStep = (x: BigInt, i: Int, r: List<Int>): List<Int> => {
  const xi = x.d.at(i);
  const s1 = am3(x.d, i, xi, r, 2 * i, 0, 1);
  const s2 = am3(x.d, i + 1, 2 * xi, s1.w, 2 * i + 1, s1.c, x.t - i - 1);
  const pos = i + x.t;
  const val = s2.w.at(pos) + s2.c;
  return val >= biDv
    ? s2.w.set(pos, val - biDv).set(pos + 1, 1)
    : s2.w.set(pos, val);
};

const sqrLoop = (x: BigInt, i: Int, r: List<Int>): List<Int> =>
  i < x.t - 1 ? sqrLoop(x, i + 1, sqrStep(x, i, r)) : r;

const sqrFinish = (x: BigInt, r: List<Int>, rt: Int): List<Int> => {
  const lastI = x.t - 1;
  const s = am3(x.d, lastI, x.d.at(lastI), r, 2 * lastI, 0, 1);
  return s.w.set(rt - 1, s.w.at(rt - 1) + s.c);
};

const sqr = (a: BigInt): BigInt => {
  const x = absBn(a);
  const rt = 2 * x.t;
  const r0 = sqrLoop(x, 0, filled(rt.natural().orElse(0), 0));
  return clamp(rt > 0 ? sqrFinish(x, r0, rt) : r0, rt, 0);
};

// ---- Division & Remainder (HAC 14.20 / Tom Wu bnpDivRemTo) ----
const compareShifted = (r: List<Int>, y: List<Int>, j: Int, k: Int): Int => {
  const diff = k >= 0 ? r.at(j + k) - y.at(k) : 0;
  return k < 0 ? 0 : diff !== 0 ? diff : compareShifted(r, y, j, k - 1);
};

const subShiftedLoop = (r: List<Int>, y: List<Int>, j: Int, ys: Int, k: Int, c: Int): List<Int> => {
  const diff = k < ys ? c + r.at(j + k) - y.at(k) : 0;
  return k < ys
    ? subShiftedLoop(r.set(j + k, diff.and(biDm)), y, j, ys, k + 1, diff.shiftRight(biDb))
    : c !== 0
      ? r.set(j + ys, r.at(j + ys) + c)
      : r;
};

const adjustQuotient = (
  r: List<Int>,
  yNeg: List<Int>,
  j: Int,
  i: Int,
  ys: Int,
  qd: Int,
): List<Int> => {
  const r1 = subShiftedLoop(r, yNeg, j, ys, 0, 0);
  const nextQd = qd - 1;
  return r1.at(i) < nextQd ? adjustQuotient(r1, yNeg, j, i, ys, nextQd) : r1;
};

const divRemStep = (
  r: List<Int>,
  yNeg: List<Int>,
  ys: Int,
  y0: Int,
  d1: number,
  d2: number,
  i: Int,
  j: Int,
): List<Int> => {
  const ri = r.at(i);
  const ri1 = r.at(i - 1);
  const qd = ri === y0
    ? biDm
    : (ri.toFloat() * d1 + (ri1 + biE).toFloat() * d2).floor().toInt().orElse(0);
  const amRes = am3(yNeg, 0, qd, r, j, 0, ys);
  const newRi = amRes.w.at(i) + amRes.c;
  const r1 = amRes.w.set(i, newRi);
  return newRi < qd ? adjustQuotient(r1, yNeg, j, i, ys, qd) : r1;
};

const divRemLoop = (
  r: List<Int>,
  yNeg: List<Int>,
  ys: Int,
  y0: Int,
  d1: number,
  d2: number,
  i: Int,
  j: Int,
): List<Int> =>
  j >= 0
    ? divRemLoop(divRemStep(r, yNeg, ys, y0, d1, d2, i, j), yNeg, ys, y0, d1, d2, i - 1, j - 1)
    : r;

const padToLimbs = (a: BigInt, len: Int): List<Int> =>
  generate(len.natural().orElse(0), (i) => (i < a.t ? a.d.at(i) : 0));

type DivRemRes = { readonly q: BigInt; readonly r: BigInt };

const divRemCore = (a: BigInt, m: BigInt, pt: BigInt, pm: BigInt): DivRemRes => {
  const nsh = biDb - nbits(pm.d.at(pm.t - 1));
  const y = nsh > 0 ? lShift(pm, nsh) : pm;
  const rNorm = nsh > 0 ? lShift(pt, nsh) : pt;
  const ys = y.t;
  const y0 = y.d.at(ys - 1);
  const yt = (y0 * biF1Scale + (ys > 1 ? y.d.at(ys - 2).shiftRight(biF2) : 0)).toFloat();
  const d1 = biFv / yt;
  const d2 = biF1Float / yt;
  const i0 = rNorm.t;
  const j0 = i0 - ys;
  const rBuf0 = padToLimbs(rNorm, i0 + 1);
  const highSet = compareShifted(rBuf0, y.d, j0, ys - 1) >= 0;
  const rBuf1 = highSet
    ? subShiftedLoop(rBuf0.set(i0, 1), y.d, j0, ys, 0, 0)
    : rBuf0;
  const rTotalLen = highSet ? i0 + 1 : i0;
  const yNegBn = sub(dlShift(bnOne, ys), y);
  const yNegLimbs = padToLimbs(yNegBn, ys);
  const rBufDone = divRemLoop(rBuf1, yNegLimbs, ys, y0, d1, d2, i0 - 1, j0 - 1);
  const qLen = rTotalLen - ys;
  const qRaw = clamp(generate(qLen.natural().orElse(0), (idx) => rBufDone.at(ys + idx)), qLen, 0);
  const qFinal = a.s !== m.s ? negate(qRaw) : qRaw;
  const rClamped = clamp(generate(ys.natural().orElse(0), (idx) => rBufDone.at(idx)), ys, 0);
  const rDenorm = nsh > 0 ? rShift(rClamped, nsh) : rClamped;
  const rFinal = a.s < 0 ? negate(rDenorm) : rDenorm;
  return { q: qFinal, r: rFinal };
};

const divRem = (a: BigInt, m: BigInt): DivRemRes => {
  const pm = absBn(m);
  const pt = absBn(a);
  return pm.t <= 0
    ? { q: bnZero, r: bnZero }
    : pt.t < pm.t
      ? { q: bnZero, r: a }
      : divRemCore(a, m, pt, pm);
};

const modBn = (a: BigInt, m: BigInt): BigInt => {
  const r = divRem(absBn(a), m).r;
  return a.s < 0 && compareTo(r, bnZero) > 0 ? sub(m, r) : r;
};

// ---- Montgomery Reduction ----
const invDigit = (m: BigInt): Int => {
  const x = m.t > 0 ? m.d.at(0) : 0;
  const y0 = x.and(3);
  const y1 = (y0 * (2 - x.and(0xf) * y0)).and(0xf);
  const y2 = (y1 * (2 - x.and(0xff) * y1)).and(0xff);
  const y3 = (y2 * (2 - (x.and(0xffff) * y2).and(0xffff))).and(0xffff);
  const y4 = (y3 * (2 - (x * y3).and(biDm))).and(biDm);
  return m.t < 1 || x.and(1) === 0 ? 0 : y4 > 0 ? biDv - y4 : -y4;
};

type Mont = {
  readonly m: BigInt;
  readonly mpl: Int;
  readonly mph: Int;
  readonly um: Int;
  readonly mt2: Int;
};

const makeMont = (m: BigInt): Mont => {
  const mp = invDigit(m);
  return {
    m: m,
    mpl: mp.and(0x7fff),
    mph: mp.shiftRight(15),
    um: (1).shiftLeft(biDb - 15) - 1,
    mt2: 2 * m.t,
  };
};

const montConvert = (mont: Mont, x: BigInt): BigInt => {
  const r = divRem(dlShift(absBn(x), mont.m.t), mont.m).r;
  return x.s < 0 && compareTo(r, bnZero) > 0 ? sub(mont.m, r) : r;
};

const propagateCarry = (d: List<Int>, j: Int, carry: Int): List<Int> => {
  const v = d.at(j) + carry;
  return v >= biDv ? propagateCarry(d.set(j, v - biDv), j + 1, 1) : d.set(j, v);
};

const montReduceStep = (mont: Mont, d: List<Int>, i: Int): List<Int> => {
  const xi = d.at(i);
  const lo = xi.and(0x7fff);
  const hiMix = (lo * mont.mph + xi.shiftRight(15) * mont.mpl).and(mont.um);
  const u0 = (lo * mont.mpl + hiMix.shiftLeft(15)).and(biDm);
  const amRes = am3(mont.m.d, 0, u0, d, i, 0, mont.m.t);
  return propagateCarry(amRes.w, i + mont.m.t, amRes.c);
};

const montReduceLoop = (mont: Mont, d: List<Int>, i: Int): List<Int> =>
  i < mont.m.t ? montReduceLoop(mont, montReduceStep(mont, d, i), i + 1) : d;

const montReduce = (mont: Mont, x: BigInt): BigInt => {
  const cap = mont.mt2 + 2;
  const padded = padToLimbs(x, cap.max(x.t));
  const reduced = montReduceLoop(mont, padded, 0);
  const shifted = drShift(clamp(reduced, padded.len(), 0), mont.m.t);
  return compareTo(shifted, mont.m) >= 0 ? sub(shifted, mont.m) : shifted;
};

const montRevert = (mont: Mont, x: BigInt): BigInt => montReduce(mont, x);
const montMul = (mont: Mont, x: BigInt, y: BigInt): BigInt => montReduce(mont, mul(x, y));
const montSqr = (mont: Mont, x: BigInt): BigInt => montReduce(mont, sqr(x));

// ---- modPowInt (for RSA public exponent e = 65537) ----
const expMontLoop = (mont: Mont, g: BigInt, e: Int, i: Int, r: BigInt): BigInt => {
  const r2 = i >= 0 ? montSqr(mont, r) : r;
  const nextR = i >= 0 && e.and((1).shiftLeft(i)) !== 0 ? montMul(mont, r2, g) : r2;
  return i >= 0 ? expMontLoop(mont, g, e, i - 1, nextR) : r;
};

const expClassicLoop = (m: BigInt, g: BigInt, e: Int, i: Int, r: BigInt): BigInt => {
  const r2 = i >= 0 ? divRem(sqr(r), m).r : r;
  const nextR = i >= 0 && e.and((1).shiftLeft(i)) !== 0 ? divRem(mul(r2, g), m).r : r2;
  return i >= 0 ? expClassicLoop(m, g, e, i - 1, nextR) : r;
};

const modPowInt = (base: BigInt, e: Int, m: BigInt): BigInt => {
  const topBit = nbits(e) - 2;
  const mont = makeMont(m);
  const gMont = montConvert(mont, base);
  const gClassic = base.s < 0 || compareTo(base, m) >= 0 ? modBn(base, m) : base;
  return e < 1
    ? bnOne
    : e < 256 || isEven(m)
      ? expClassicLoop(m, gClassic, e, topBit, gClassic)
      : montRevert(mont, expMontLoop(mont, gMont, e, topBit, gMont));
};

// ---- Sliding-window k-ary modPow (HAC 14.85 / Tom Wu bnModPow) ----
const precomputeOddPowers = (
  mont: Mont,
  g2: BigInt,
  g: List<BigInt>,
  n: Int,
  km: Int,
): List<BigInt> =>
  n <= km ? precomputeOddPowers(mont, g2, g.set(n, montMul(mont, g2, g.at(n - 2))), n + 2, km) : g;

type TrimWin = { readonly w: Int; readonly n: Int };

const trimEvenBits = (w: Int, n: Int): TrimWin =>
  w.and(1) === 0 ? trimEvenBits(w.shiftRight(1), n - 1) : { w: w, n: n };

const sqrTimesMont = (mont: Mont, r: BigInt, n: Int): BigInt =>
  n > 0 ? sqrTimesMont(mont, montSqr(mont, r), n - 1) : r;

type ZeroScan = { readonly r: BigInt; readonly i: Int; readonly j: Int };

const skipZeroBitsMont = (mont: Mont, e: BigInt, r: BigInt, i: Int, j: Int): ZeroScan => {
  const bitZero = j >= 0 && e.d.at(j).and((1).shiftLeft(i)) === 0;
  const nextI = i - 1 < 0 ? biDb - 1 : i - 1;
  const nextJ = i - 1 < 0 ? j - 1 : j;
  return bitZero ? skipZeroBitsMont(mont, e, montSqr(mont, r), nextI, nextJ) : { r: r, i: i, j: j };
};

const modPowWindowStep = (
  mont: Mont,
  e: BigInt,
  g: List<BigInt>,
  k: Int,
  k1: Int,
  km: Int,
  r: BigInt,
  is1: boolean,
  i: Int,
  j: Int,
): ZeroScan => {
  const ej = e.d.at(j);
  const wHi = i >= k1
    ? ej.shiftRight(i - k1).and(km)
    : ej.and((1).shiftLeft(i + 1) - 1).shiftLeft(k1 - i)
        .or(j > 0 ? e.d.at(j - 1).shiftRight(biDb + i - k1) : 0);
  const tw = trimEvenBits(wHi, k);
  const i1 = i - tw.n < 0 ? i - tw.n + biDb : i - tw.n;
  const j1 = i - tw.n < 0 ? j - 1 : j;
  const rNext = is1
    ? g.at(tw.w)
    : montMul(mont, sqrTimesMont(mont, r, tw.n), g.at(tw.w));
  return skipZeroBitsMont(mont, e, rNext, i1, j1);
};

const modPowWindowLoop = (
  mont: Mont,
  e: BigInt,
  g: List<BigInt>,
  k: Int,
  k1: Int,
  km: Int,
  r: BigInt,
  is1: boolean,
  i: Int,
  j: Int,
): BigInt => {
  const next = j >= 0 ? modPowWindowStep(mont, e, g, k, k1, km, r, is1, i, j) : { r: r, i: i, j: j };
  return j >= 0 ? modPowWindowLoop(mont, e, g, k, k1, km, next.r, false, next.i, next.j) : r;
};

const modPow = (base: BigInt, e: BigInt, m: BigInt): BigInt => {
  const bits = bitLength(e);
  const k = bits < 18 ? 1 : bits < 48 ? 3 : bits < 144 ? 4 : bits < 768 ? 5 : 6;
  const k1 = k - 1;
  const km = (1).shiftLeft(k) - 1;
  const mont = makeMont(m);
  const g1 = montConvert(mont, base);
  const gInit = filled((km + 1).natural().orElse(2), bnZero).set(1, g1);
  const g = k > 1 ? precomputeOddPowers(mont, montSqr(mont, g1), gInit, 3, km) : gInit;
  const jStart = e.t - 1;
  const iStart = jStart >= 0 ? nbits(e.d.at(jStart)) - 1 : 0;
  return bits <= 0 ? bnOne : montRevert(mont, modPowWindowLoop(mont, e, g, k, k1, km, bnOne, true, iStart, jStart));
};

// ---- Arcfour (RC4) PRNG from Octane/crypto.js ----
type Arcfour = { readonly s: List<Int>; readonly i: Int; readonly j: Int };

const arc4KsaLoop = (s: List<Int>, key: List<Int>, keyLen: Int, i: Int, j: Int): List<Int> => {
  const si = i < 256 ? s.at(i) : 0;
  const keyLenNz = keyLen.nonZero().orElse(1);
  const nj = i < 256 ? (j + si + key.at(i % keyLenNz)).and(255) : j;
  const sj = i < 256 ? s.at(nj) : 0;
  return i < 256 ? arc4KsaLoop(s.set(i, sj).set(nj, si), key, keyLen, i + 1, nj) : s;
};

const makeArcfour = (pool: List<Int>): Arcfour => ({
  s: arc4KsaLoop(range(0, 256), pool, pool.len(), 0, 0),
  i: 0,
  j: 0,
});

type RngByte = { readonly byte: Int; readonly rng: Arcfour };

const arc4Next = (rng: Arcfour): RngByte => {
  const ni = (rng.i + 1).and(255);
  const si = rng.s.at(ni);
  const nj = (rng.j + si).and(255);
  const sj = rng.s.at(nj);
  const ns = rng.s.set(ni, sj).set(nj, si);
  const out = ns.at((si + sj).and(255));
  return { byte: out, rng: { s: ns, i: ni, j: nj } };
};

const arc4NextNonZero = (rng: Arcfour): RngByte => {
  const r = arc4Next(rng);
  return r.byte === 0 ? arc4NextNonZero(r.rng) : r;
};

// Deterministic pool initialization matching Octane/crypto.js seed_time(1122926989487)
const initPoolLoop = (pool: List<Int>, i: Int, state: Int): List<Int> => {
  const nextState = (state * 1664525 + 1013904223).and(0xffffffff);
  const hi = nextState.shiftRight(16).and(255);
  const lo = nextState.shiftRight(8).and(255);
  return i < 256
    ? initPoolLoop(pool.set(i, hi).set(i + 1, lo), i + 2, nextState)
    : pool;
};

const seedPoolInt = (pool: List<Int>, off: Int, x: Int): List<Int> =>
  pool
    .set(off, pool.at(off).xor(x.and(255)))
    .set(off + 1, pool.at(off + 1).xor(x.shiftRight(8).and(255)))
    .set(off + 2, pool.at(off + 2).xor(x.shiftRight(16).and(255)))
    .set(off + 3, pool.at(off + 3).xor(x.shiftRight(24).and(255)));

const initialRng: Arcfour = makeArcfour(
  seedPoolInt(seedPoolInt(initPoolLoop(filled(256, 0), 0, 0x12345678), 0, 1122926989487), 4, 1122926989487),
);

// ---- PKCS#1 v1.5 Type 2 Pad & Unpad ----
type PadResult = { readonly m: BigInt; readonly rng: Arcfour };

const copyMsgBytes = (ba: List<Byte>, msg: Bytes, msgIdx: Int, baIdx: Int): List<Byte> =>
  msgIdx >= 0
    ? copyMsgBytes(ba.set(baIdx, msg.at(msgIdx).orElse(0).toByteWrapping()), msg, msgIdx - 1, baIdx - 1)
    : ba;

const fillPadLoop = (ba: List<Byte>, idx: Int, rng: Arcfour): { readonly ba: List<Byte>; readonly rng: Arcfour } => {
  const nxt = idx >= 2 ? arc4NextNonZero(rng) : { byte: 0, rng: rng };
  return idx >= 2
    ? fillPadLoop(ba.set(idx, nxt.byte.toByteWrapping()), idx - 1, nxt.rng)
    : { ba: ba, rng: rng };
};

const zeroByte: Byte = 0;
const twoByte: Byte = 2;

const pkcs1Pad2 = (msg: Bytes, nBytes: Int, rng: Arcfour): PadResult => {
  const mLen = msg.length();
  const ba0 = filled(nBytes.natural().orElse(0), zeroByte);
  const ba1 = copyMsgBytes(ba0, msg, mLen - 1, nBytes - 1);
  const sepIdx = nBytes - mLen - 1;
  const ba2 = ba1.set(sepIdx, zeroByte);
  const filledPad = fillPadLoop(ba2, sepIdx - 1, rng);
  const baFinal = filledPad.ba.set(1, twoByte).set(0, zeroByte);
  return { m: fromBytes(packBytes(baFinal)), rng: filledPad.rng };
};

const findZeroSep = (bs: Bytes, i: Int, len: Int): Int =>
  i >= len ? -1 : bs.at(i).orElse(0) === 0 ? i : findZeroSep(bs, i + 1, len);

const pkcs1Unpad2 = (d: BigInt, nBytes: Int): Option<Bytes> => {
  const bs = toBytes(d);
  const len = bs.length();
  const sep = len === nBytes - 1 && bs.at(0).orElse(0) === 2 ? findZeroSep(bs, 1, len) : -1;
  return sep < 0 ? none<Bytes>() : some(bs.slice(sep + 1, len));
};

// ---- RSA Key, Public Encrypt, Private CRT Decrypt ----
type RsaKey = {
  readonly n: BigInt;
  readonly e: Int;
  readonly p: BigInt;
  readonly q: BigInt;
  readonly dmp1: BigInt;
  readonly dmq1: BigInt;
  readonly coeff: BigInt;
  readonly nBytes: Int;
};

const nHex = "a5261939975948bb7a58dffe5ff54e65f0498f9175f5a09288810b8975871e99af3b5dd94057b0fc07535f5f97444504fa35169d461d0d30cf0192e307727c065168c788771c561a9400fb49175e9e6aa4e23fe11af69e9412dd23b0cb6684c4c2429bce139e848ab26d0829073351f4acd36074eafd036a5eb83359d2a698d3";
const pHex = "d090ce58a92c75233a6486cb0a9209bf3583b64f540c76f5294bb97d285eed33aec220bde14b2417951178ac152ceab6da7090905b478195498b352048f15e7d";
const qHex = "cab575dc652bb66df15a0359609d51d1db184750c00c6698b90ef3465c99655103edbf0d54c56aec0ce3c4d22592338092a126a0cc49f65a4a30d222b411e58f";
const dmp1Hex = "1a24bca8e273df2f0e47c199bbf678604e7df7215480c77c8db39f49b000ce2cf7500038acfff5433b7d582a01f1826e6f4d42e1c57f5e1fef7b12aabc59fd25";
const dmq1Hex = "3d06982efbbe47339e1f6d36b1216b8a741d410b0c662f54f7118b27b9a4ec9d914337eb39841d8666f3034408cf94f5b62f11c402fc994fe15a05493150d9fd";
const coeffHex = "3a3e731acd8960b7ff9eb81a7ff93bd1cfa74cbd56987db58b4594fb09c09084db1734c8143f98b602b981aaa9243ca28deb69b5b280ee8dcee0fd2625e53250";

const rsaN = fromHex(nHex);
const rsaKey: RsaKey = {
  n: rsaN,
  e: 0x10001,
  p: fromHex(pHex),
  q: fromHex(qHex),
  dmp1: fromHex(dmp1Hex),
  dmq1: fromHex(dmq1Hex),
  coeff: fromHex(coeffHex),
  nBytes: (bitLength(rsaN) + 7).shiftRight(3),
};

type EncryptRes = { readonly hex: string; readonly rng: Arcfour };

const rsaEncrypt = (key: RsaKey, msg: Bytes, rng: Arcfour): EncryptRes => {
  const padded = pkcs1Pad2(msg, key.nBytes, rng);
  const c = modPowInt(padded.m, key.e, key.n);
  const h = toHex(c);
  const evenH = h.length().and(1) === 0 ? h : "0" + h;
  return { hex: evenH, rng: padded.rng };
};

const raiseAbove = (xp: BigInt, xq: BigInt, p: BigInt): BigInt =>
  compareTo(xp, xq) < 0 ? raiseAbove(add(xp, p), xq, p) : xp;

const rsaDoPrivateCrt = (key: RsaKey, c: BigInt): BigInt => {
  const xp0 = modPow(modBn(c, key.p), key.dmp1, key.p);
  const xq = modPow(modBn(c, key.q), key.dmq1, key.q);
  const xp = raiseAbove(xp0, xq, key.p);
  return add(mul(modBn(mul(sub(xp, xq), key.coeff), key.p), key.q), xq);
};

const rsaDecrypt = (key: RsaKey, cipherHex: string): Option<Bytes> => {
  const c = fromHex(cipherHex);
  const m = rsaDoPrivateCrt(key, c);
  return pkcs1Unpad2(m, key.nBytes);
};

const plainBytes = utf8(
  "The quick brown fox jumped over the extremely lazy frog! " +
  "Now is the time for all good men to come to the party.",
);

type RsaAcc = {
  readonly rng: Arcfour;
  readonly matched: Int;
  readonly firstPrefix: string;
  readonly lastPrefix: string;
};

const stepBench = (iter: Int, acc: RsaAcc): RsaAcc => {
  const enc = rsaEncrypt(rsaKey, plainBytes, acc.rng);
  const dec = rsaDecrypt(rsaKey, enc.hex);
  const same = dec.map((b) => b === plainBytes).orElse(false);
  const prefix = enc.hex.slice(0, 32);
  return {
    rng: enc.rng,
    matched: same ? acc.matched + 1 : acc.matched,
    firstPrefix: iter === 0 ? prefix : acc.firstPrefix,
    lastPrefix: prefix,
  };
};

const bench = (iter: Int, total: Int, acc: RsaAcc): RsaAcc =>
  iter < total ? bench(iter + 1, total, stepBench(iter, acc)) : acc;

const res = bench(0, 30, { rng: initialRng, matched: 0, firstPrefix: "", lastPrefix: "" });
const valid = res.matched === 30;
export const main: Main = print(res.firstPrefix, res.lastPrefix, res.matched, valid);
