// Extended crypto benchmark: FIPS 180-4 SHA-512 (Node twin using BigInt + BigUint64Array).
"use strict";

const MASK64 = 0xffffffffffffffffn;

const K = new BigUint64Array([
  0x428a2f98d728ae22n, 0x7137449123ef65cdn, 0xb5c0fbcfec4d3b2fn, 0xe9b5dba58189dbbcn,
  0x3956c25bf348b538n, 0x59f111f1b605d019n, 0x923f82a4af194f9bn, 0xab1c5ed5da6d8118n,
  0xd807aa98a3030242n, 0x12835b0145706fben, 0x243185be4ee4b28cn, 0x550c7dc3d5ffb4e2n,
  0x72be5d74f27b896fn, 0x80deb1fe3b1696b1n, 0x9bdc06a725c71235n, 0xc19bf174cf692694n,
  0xe49b69c19ef14ad2n, 0xefbe4786384f25e3n, 0x0fc19dc68b8cd5b5n, 0x240ca1cc77ac9c65n,
  0x2de92c6f592b0275n, 0x4a7484aa6ea6e483n, 0x5cb0a9dcbd41fbd4n, 0x76f988da831153b5n,
  0x983e5152ee66dfabn, 0xa831c66d2db43210n, 0xb00327c898fb213fn, 0xbf597fc7beef0ee4n,
  0xc6e00bf33da88fc2n, 0xd5a79147930aa725n, 0x06ca6351e003826fn, 0x142929670a0e6e70n,
  0x27b70a8546d22ffcn, 0x2e1b21385c26c926n, 0x4d2c6dfc5ac42aedn, 0x53380d139d95b3dfn,
  0x650a73548baf63den, 0x766a0abb3c77b2a8n, 0x81c2c92e47edaee6n, 0x92722c851482353bn,
  0xa2bfe8a14cf10364n, 0xa81a664bbc423001n, 0xc24b8b70d0f89791n, 0xc76c51a30654be30n,
  0xd192e819d6ef5218n, 0xd69906245565a910n, 0xf40e35855771202an, 0x106aa07032bbd1b8n,
  0x19a4c116b8d2d0c8n, 0x1e376c085141ab53n, 0x2748774cdf8eeb99n, 0x34b0bcb5e19b48a8n,
  0x391c0cb3c5c95a63n, 0x4ed8aa4ae3418acbn, 0x5b9cca4f7763e373n, 0x682e6ff3d6b2b8a3n,
  0x748f82ee5defb2fcn, 0x78a5636f43172f60n, 0x84c87814a1f0ab72n, 0x8cc702081a6439ecn,
  0x90befffa23631e28n, 0xa4506cebde82bde9n, 0xbef9a3f7b2c67915n, 0xc67178f2e372532bn,
  0xca273eceea26619cn, 0xd186b8c721c0c207n, 0xeada7dd6cde0eb1en, 0xf57d4f7fee6ed178n,
  0x06f067aa72176fban, 0x0a637dc5a2c898a6n, 0x113f9804bef90daen, 0x1b710b35131c471bn,
  0x28db77f523047d84n, 0x32caab7b40c72493n, 0x3c9ebe0a15c9bebcn, 0x431d67c49c100d4cn,
  0x4cc5d4becb3e42b6n, 0x597f299cfc657e2an, 0x5fcb6fab3ad6faecn, 0x6c44198c4a475817n,
]);

const H_INIT = new BigUint64Array([
  0x6a09e667f3bcc908n, 0xbb67ae8584caa73bn,
  0x3c6ef372fe94f82bn, 0xa54ff53a5f1d36f1n,
  0x510e527fade682d1n, 0x9b05688c2b3e6c1fn,
  0x1f83d9abfb41bd6bn, 0x5be0cd19137e2179n,
]);

const w = new BigUint64Array(80);

function rotr64(x, n) {
  return ((x >> n) | (x << (64n - n))) & MASK64;
}

function sha512Bytes(msg) {
  const len = msg.length;
  const gap = (239 - (len % 128)) % 128;
  const padded = Buffer.alloc(len + 1 + gap + 16);
  msg.copy(padded);
  padded[len] = 0x80;
  padded.writeBigUInt64BE(0n, padded.length - 16);
  padded.writeBigUInt64BE(BigInt(len) * 8n, padded.length - 8);

  let h0 = H_INIT[0], h1 = H_INIT[1], h2 = H_INIT[2], h3 = H_INIT[3];
  let h4 = H_INIT[4], h5 = H_INIT[5], h6 = H_INIT[6], h7 = H_INIT[7];

  for (let off = 0; off < padded.length; off += 128) {
    for (let i = 0; i < 16; i++) {
      w[i] = padded.readBigUInt64BE(off + i * 8);
    }
    for (let i = 16; i < 80; i++) {
      const w15 = w[i - 15];
      const w2 = w[i - 2];
      const s0 = rotr64(w15, 1n) ^ rotr64(w15, 8n) ^ (w15 >> 7n);
      const s1 = rotr64(w2, 19n) ^ rotr64(w2, 61n) ^ (w2 >> 6n);
      w[i] = (w[i - 16] + s0 + w[i - 7] + s1) & MASK64;
    }

    let a = h0, b = h1, c = h2, d = h3;
    let e = h4, f = h5, g = h6, h = h7;

    for (let i = 0; i < 80; i++) {
      const sig1 = rotr64(e, 14n) ^ rotr64(e, 18n) ^ rotr64(e, 41n);
      const ch = (e & f) ^ ((~e & MASK64) & g);
      const t1 = (h + sig1 + ch + K[i] + w[i]) & MASK64;
      const sig0 = rotr64(a, 28n) ^ rotr64(a, 34n) ^ rotr64(a, 39n);
      const maj = (a & b) ^ (a & c) ^ (b & c);
      const t2 = (sig0 + maj) & MASK64;
      h = g;
      g = f;
      f = e;
      e = (d + t1) & MASK64;
      d = c;
      c = b;
      b = a;
      a = (t1 + t2) & MASK64;
    }

    h0 = (h0 + a) & MASK64;
    h1 = (h1 + b) & MASK64;
    h2 = (h2 + c) & MASK64;
    h3 = (h3 + d) & MASK64;
    h4 = (h4 + e) & MASK64;
    h5 = (h5 + f) & MASK64;
    h6 = (h6 + g) & MASK64;
    h7 = (h7 + h) & MASK64;
  }

  const out = Buffer.allocUnsafe(64);
  out.writeBigUInt64BE(h0, 0);
  out.writeBigUInt64BE(h1, 8);
  out.writeBigUInt64BE(h2, 16);
  out.writeBigUInt64BE(h3, 24);
  out.writeBigUInt64BE(h4, 32);
  out.writeBigUInt64BE(h5, 40);
  out.writeBigUInt64BE(h6, 48);
  out.writeBigUInt64BE(h7, 56);
  return out;
}

const expectedAbc =
  "ddaf35a193617abacc417349ae20413112e6fa4e89a97ea20a9eeee64b55d39a" +
  "2192992a274fc1a836ba3c23a3feebbd454d4423643ce80e2a9ac94fa54ca49f";

const expectedTwoBlock =
  "8e959b75dae313da8cf4f72814fc143f8f7779c6eb9f7fa17299aeadb6889018" +
  "501d289e4900f7e4331b99dec4b5433ac7d329eeb6dd26545e96e55b874be909";

const twoBlockInput =
  "abcdefghbcdefghicdefghijdefghijkefghijklfghijklmghijklmnhijklmno" +
  "ijklmnopjklmnopqklmnopqrlmnopqrsmnopqrstnopqrstu";

const abcBytes = sha512Bytes(Buffer.from("abc", "utf8"));
const abcHex = abcBytes.toString("hex");
const twoBlockHex = sha512Bytes(Buffer.from(twoBlockInput, "utf8")).toString("hex");

let state = abcBytes;
for (let i = 0; i < 25000; i++) {
  state = sha512Bytes(state);
}
const chainedHex = state.toString("hex");
const valid = abcHex === expectedAbc && twoBlockHex === expectedTwoBlock;

console.log(abcHex, twoBlockHex, chainedHex, valid);
