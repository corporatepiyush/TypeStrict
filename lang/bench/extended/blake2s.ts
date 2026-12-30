// Extended crypto benchmark: RFC 7693 BLAKE2s-256 in pure TypeStrict.
type U32 = Integer<"u32">;

const zeroU32: U32 = 0;
const ffU32: U32 = 0xffffffff;
const maskByte: U32 = 0xff;
const maskMid: U32 = 0xff00;

const iv0: U32 = 0x6a09e667;
const iv1: U32 = 0xbb67ae85;
const iv2: U32 = 0x3c6ef372;
const iv3: U32 = 0xa54ff53a;
const iv4: U32 = 0x510e527f;
const iv5: U32 = 0x9b05688c;
const iv6: U32 = 0x1f83d9ab;
const iv7: U32 = 0x5be0cd19;

// Parameter block for unkeyed BLAKE2s-256: fanout=1, depth=1, keylen=0, digestlen=32.
const param0: U32 = 0x01010020;

const sigma: List<Int> = list(
   0,  1,  2,  3,  4,  5,  6,  7,  8,  9, 10, 11, 12, 13, 14, 15,
  14, 10,  4,  8,  9, 15, 13,  6,  1, 12,  0,  2, 11,  7,  5,  3,
  11,  8, 12,  0,  5,  2, 15, 13, 10, 14,  3,  6,  7,  1,  9,  4,
   7,  9,  3,  1, 13, 12, 11, 14,  2,  6,  5, 10,  4,  0, 15,  8,
   9,  0,  5,  7,  2,  4, 10, 15, 14,  1, 11, 12,  6,  8,  3, 13,
   2, 12,  6, 10,  0, 11,  8,  3,  4, 13,  7,  5, 15, 14,  1,  9,
  12,  5,  1, 15, 14, 13,  4, 10,  0,  7,  6,  3,  9,  2,  8, 11,
  13, 11,  7, 14, 12,  1,  3,  9,  5,  0, 15,  4,  8,  6,  2, 10,
   6, 15, 14,  9, 11,  3,  0,  8, 12,  2, 13,  7,  1,  4, 10,  5,
  10,  2,  8,  4,  7,  6,  1,  5, 15, 11,  9, 14,  3, 12, 13,  0,
);

type Hash8 = {
  readonly h0: U32; readonly h1: U32; readonly h2: U32; readonly h3: U32;
  readonly h4: U32; readonly h5: U32; readonly h6: U32; readonly h7: U32;
};

type Work16 = {
  readonly v0: U32; readonly v1: U32; readonly v2: U32; readonly v3: U32;
  readonly v4: U32; readonly v5: U32; readonly v6: U32; readonly v7: U32;
  readonly v8: U32; readonly v9: U32; readonly v10: U32; readonly v11: U32;
  readonly v12: U32; readonly v13: U32; readonly v14: U32; readonly v15: U32;
};

type Quad = { readonly a: U32; readonly b: U32; readonly c: U32; readonly d: U32 };

const initState: Hash8 = {
  h0: iv0.xor(param0), h1: iv1, h2: iv2, h3: iv3,
  h4: iv4, h5: iv5, h6: iv6, h7: iv7,
};

const zeroBlock16: List<U32> = filled(16, zeroU32);

const bswap32 = (x: U32): U32 =>
  x.and(maskByte).shiftLeft(24)
    .or(x.and(maskMid).shiftLeft(8))
    .or(x.shiftRight(8).and(maskMid))
    .or(x.shiftRight(24).and(maskByte));

const word32le = (x: U32): Bytes => word32be(bswap32(x));

const loadPartialLE = (data: Bytes, off: Int, len: Int): U32 => {
  const b0 = off < len ? data.at(off).orElse(0).toU32Wrapping() : zeroU32;
  const b1 = off + 1 < len ? data.at(off + 1).orElse(0).toU32Wrapping() : zeroU32;
  const b2 = off + 2 < len ? data.at(off + 2).orElse(0).toU32Wrapping() : zeroU32;
  const b3 = off + 3 < len ? data.at(off + 3).orElse(0).toU32Wrapping() : zeroU32;
  return b0.or(b1.shiftLeft(8)).or(b2.shiftLeft(16)).or(b3.shiftLeft(24));
};

const loadWordLE = (data: Bytes, off: Int, len: Int): U32 =>
  off + 4 <= len
    ? bswap32(data.int32At(off).orElse(0).toU32Wrapping())
    : loadPartialLE(data, off, len);

const loadBlockLE = (data: Bytes, from: Int, len: Int, m: List<U32>, i: Int): List<U32> =>
  i < 16 ? loadBlockLE(data, from, len, m.set(i, loadWordLE(data, from + i * 4, len)), i + 1) : m;

const gMix = (a0: U32, b0: U32, c0: U32, d0: U32, x: U32, y: U32): Quad => {
  const a1 = a0.addWrapping(b0).addWrapping(x);
  const d1 = d0.xor(a1).rotateRight(16);
  const c1 = c0.addWrapping(d1);
  const b1 = b0.xor(c1).rotateRight(12);
  const a2 = a1.addWrapping(b1).addWrapping(y);
  const d2 = d1.xor(a2).rotateRight(8);
  const c2 = c1.addWrapping(d2);
  const b2 = b1.xor(c2).rotateRight(7);
  return { a: a2, b: b2, c: c2, d: d2 };
};

const runRound = (v: Work16, m: List<U32>, r: Int): Work16 => {
  const base = r * 16;
  const q0 = gMix(v.v0, v.v4, v.v8, v.v12, m.at(sigma.at(base)), m.at(sigma.at(base + 1)));
  const q1 = gMix(v.v1, v.v5, v.v9, v.v13, m.at(sigma.at(base + 2)), m.at(sigma.at(base + 3)));
  const q2 = gMix(v.v2, v.v6, v.v10, v.v14, m.at(sigma.at(base + 4)), m.at(sigma.at(base + 5)));
  const q3 = gMix(v.v3, v.v7, v.v11, v.v15, m.at(sigma.at(base + 6)), m.at(sigma.at(base + 7)));

  const d0 = gMix(q0.a, q1.b, q2.c, q3.d, m.at(sigma.at(base + 8)), m.at(sigma.at(base + 9)));
  const d1 = gMix(q1.a, q2.b, q3.c, q0.d, m.at(sigma.at(base + 10)), m.at(sigma.at(base + 11)));
  const d2 = gMix(q2.a, q3.b, q0.c, q1.d, m.at(sigma.at(base + 12)), m.at(sigma.at(base + 13)));
  const d3 = gMix(q3.a, q0.b, q1.c, q2.d, m.at(sigma.at(base + 14)), m.at(sigma.at(base + 15)));

  return {
    v0: d0.a, v1: d1.a, v2: d2.a, v3: d3.a,
    v4: d3.b, v5: d0.b, v6: d1.b, v7: d2.b,
    v8: d2.c, v9: d3.c, v10: d0.c, v11: d1.c,
    v12: d1.d, v13: d2.d, v14: d3.d, v15: d0.d,
  };
};

const roundsLoop = (v: Work16, m: List<U32>, r: Int): Work16 =>
  r < 10 ? roundsLoop(runRound(v, m, r), m, r + 1) : v;

const compress = (h: Hash8, m: List<U32>, tLow: U32, tHigh: U32, isLast: boolean): Hash8 => {
  const v0: Work16 = {
    v0: h.h0, v1: h.h1, v2: h.h2, v3: h.h3,
    v4: h.h4, v5: h.h5, v6: h.h6, v7: h.h7,
    v8: iv0, v9: iv1, v10: iv2, v11: iv3,
    v12: iv4.xor(tLow),
    v13: iv5.xor(tHigh),
    v14: isLast ? iv6.xor(ffU32) : iv6,
    v15: iv7,
  };
  const w = roundsLoop(v0, m, 0);
  return {
    h0: h.h0.xor(w.v0).xor(w.v8),
    h1: h.h1.xor(w.v1).xor(w.v9),
    h2: h.h2.xor(w.v2).xor(w.v10),
    h3: h.h3.xor(w.v3).xor(w.v11),
    h4: h.h4.xor(w.v4).xor(w.v12),
    h5: h.h5.xor(w.v5).xor(w.v13),
    h6: h.h6.xor(w.v6).xor(w.v14),
    h7: h.h7.xor(w.v7).xor(w.v15),
  };
};

const processBlocks = (data: Bytes, from: Int, len: Int, h: Hash8): Hash8 => {
  const isLast = len - from <= 64;
  const endOffset = isLast ? len : from + 64;
  const tLow = endOffset.toU32Wrapping();
  const tHigh = endOffset.shiftRight(32).toU32Wrapping();
  const m = loadBlockLE(data, from, len, zeroBlock16, 0);
  const nextH = compress(h, m, tLow, tHigh, isLast);
  return isLast ? nextH : processBlocks(data, from + 64, len, nextH);
};

const hashToBytes = (h: Hash8): Bytes =>
  joinBytes(list(
    word32le(h.h0), word32le(h.h1), word32le(h.h2), word32le(h.h3),
    word32le(h.h4), word32le(h.h5), word32le(h.h6), word32le(h.h7),
  ));

const blake2sBytes = (data: Bytes): Bytes =>
  hashToBytes(processBlocks(data, 0, data.length(), initState));

const chainHashes = (state: Bytes, rem: Int): Bytes =>
  rem <= 0 ? state : chainHashes(blake2sBytes(state), rem - 1);

const expectedAbc = "508c5e8c327c14e2e1a72ba34eeb452f37458b209ed63a294d999b4c86675982";

const abcDigest = blake2sBytes(utf8("abc")).hex();
const multiPayload = packBytes(generate(200, (i) => ((i * 37 + 11) % 256).toByteWrapping()));
const multiDigestBytes = blake2sBytes(multiPayload);
const multiDigest = multiDigestBytes.hex();
const chainedDigest = chainHashes(multiDigestBytes, 100000).hex();
const valid = abcDigest === expectedAbc;

export const main: Main = print(abcDigest, multiDigest, chainedDigest, valid);
