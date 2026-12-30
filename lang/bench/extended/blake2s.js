// Extended crypto benchmark: RFC 7693 BLAKE2s-256 (Node twin).
"use strict";

const IV = new Uint32Array([
  0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a,
  0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19,
]);

const SIGMA = new Uint8Array([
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
]);

const v = new Uint32Array(16);
const m = new Uint32Array(16);

function rotr32(x, n) {
  return (x >>> n) | (x << (32 - n));
}

function gMix(a, b, c, d, x, y) {
  v[a] = (v[a] + v[b] + x) >>> 0;
  v[d] = rotr32(v[d] ^ v[a], 16) >>> 0;
  v[c] = (v[c] + v[d]) >>> 0;
  v[b] = rotr32(v[b] ^ v[c], 12) >>> 0;
  v[a] = (v[a] + v[b] + y) >>> 0;
  v[d] = rotr32(v[d] ^ v[a], 8) >>> 0;
  v[c] = (v[c] + v[d]) >>> 0;
  v[b] = rotr32(v[b] ^ v[c], 7) >>> 0;
}

function compress(h, tLow, tHigh, isLast) {
  for (let i = 0; i < 8; i++) {
    v[i] = h[i];
    v[i + 8] = IV[i];
  }
  v[12] = (v[12] ^ tLow) >>> 0;
  v[13] = (v[13] ^ tHigh) >>> 0;
  if (isLast) v[14] = (v[14] ^ 0xffffffff) >>> 0;

  for (let r = 0; r < 10; r++) {
    const base = r * 16;
    gMix(0, 4,  8, 12, m[SIGMA[base]],      m[SIGMA[base + 1]]);
    gMix(1, 5,  9, 13, m[SIGMA[base + 2]],  m[SIGMA[base + 3]]);
    gMix(2, 6, 10, 14, m[SIGMA[base + 4]],  m[SIGMA[base + 5]]);
    gMix(3, 7, 11, 15, m[SIGMA[base + 6]],  m[SIGMA[base + 7]]);
    gMix(0, 5, 10, 15, m[SIGMA[base + 8]],  m[SIGMA[base + 9]]);
    gMix(1, 6, 11, 12, m[SIGMA[base + 10]], m[SIGMA[base + 11]]);
    gMix(2, 7,  8, 13, m[SIGMA[base + 12]], m[SIGMA[base + 13]]);
    gMix(3, 4,  9, 14, m[SIGMA[base + 14]], m[SIGMA[base + 15]]);
  }

  for (let i = 0; i < 8; i++) {
    h[i] = (h[i] ^ v[i] ^ v[i + 8]) >>> 0;
  }
}

function blake2sBytes(data) {
  const h = new Uint32Array(IV);
  h[0] = (h[0] ^ 0x01010020) >>> 0;
  const len = data.length;
  let from = 0;
  while (true) {
    const isLast = len - from <= 64;
    const endOffset = isLast ? len : from + 64;
    m.fill(0);
    for (let i = 0; i < 16; i++) {
      const off = from + i * 4;
      if (off + 4 <= len) {
        m[i] = (data[off] | (data[off + 1] << 8) | (data[off + 2] << 16) | (data[off + 3] << 24)) >>> 0;
      } else if (off < len) {
        let w = 0;
        for (let k = 0; k < 4 && off + k < len; k++) {
          w |= data[off + k] << (k * 8);
        }
        m[i] = w >>> 0;
      }
    }
    compress(h, endOffset >>> 0, Math.floor(endOffset / 0x100000000) >>> 0, isLast);
    if (isLast) break;
    from += 64;
  }

  const out = Buffer.allocUnsafe(32);
  for (let i = 0; i < 8; i++) {
    out.writeUInt32LE(h[i], i * 4);
  }
  return out;
}

const expectedAbc = "508c5e8c327c14e2e1a72ba34eeb452f37458b209ed63a294d999b4c86675982";

const abcDigest = blake2sBytes(Buffer.from("abc", "utf8")).toString("hex");
const multiPayload = Buffer.allocUnsafe(200);
for (let i = 0; i < 200; i++) multiPayload[i] = (i * 37 + 11) & 0xff;
const multiDigestBytes = blake2sBytes(multiPayload);
const multiDigest = multiDigestBytes.toString("hex");

let state = multiDigestBytes;
for (let i = 0; i < 100000; i++) {
  state = blake2sBytes(state);
}
const chainedDigest = state.toString("hex");
const valid = abcDigest === expectedAbc;

console.log(abcDigest, multiDigest, chainedDigest, valid);
