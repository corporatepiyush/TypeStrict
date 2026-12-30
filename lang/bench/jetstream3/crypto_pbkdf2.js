// JetStream 3.0: SeaMonster stanford-crypto-pbkdf2 (Node twin — pure-JS SJCL SHA-256 + HMAC + PBKDF2).
"use strict";

const K = new Uint32Array([
  0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4, 0xab1c5ed5,
  0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe, 0x9bdc06a7, 0xc19bf174,
  0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f, 0x4a7484aa, 0x5cb0a9dc, 0x76f988da,
  0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7, 0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967,
  0x27b70a85, 0x2e1b2138, 0x4d2c6dfc, 0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85,
  0xa2bfe8a1, 0xa81a664b, 0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070,
  0x19a4c116, 0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
  0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7, 0xc67178f2,
]);

const SHA_INIT = [
  0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a,
  0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19,
];

function compress(state, block16) {
  const w = new Uint32Array(block16);
  let a = state[0], b = state[1], c = state[2], d = state[3];
  let e = state[4], f = state[5], g = state[6], h = state[7];
  for (let i = 0; i < 64; i++) {
    let wi;
    if (i < 16) {
      wi = w[i];
    } else {
      const x = w[(i + 1) & 15];
      const y = w[(i + 14) & 15];
      const s0 = ((x >>> 7) | (x << 25)) ^ ((x >>> 18) | (x << 14)) ^ (x >>> 3);
      const s1 = ((y >>> 17) | (y << 15)) ^ ((y >>> 19) | (y << 13)) ^ (y >>> 10);
      wi = w[i & 15] = (w[i & 15] + s0 + w[(i + 9) & 15] + s1) >>> 0;
    }
    const ep1 = ((e >>> 6) | (e << 26)) ^ ((e >>> 11) | (e << 21)) ^ ((e >>> 25) | (e << 7));
    const ch = g ^ (e & (f ^ g));
    const t1 = (wi + h + ep1 + ch + K[i]) >>> 0;
    const ep0 = ((a >>> 2) | (a << 30)) ^ ((a >>> 13) | (a << 19)) ^ ((a >>> 22) | (a << 10));
    const maj = (a & b) ^ (c & (a ^ b));
    h = g; g = f; f = e;
    e = (d + t1) >>> 0;
    d = c; c = b; b = a;
    a = (t1 + ep0 + maj) >>> 0;
  }
  return [
    (state[0] + a) >>> 0, (state[1] + b) >>> 0, (state[2] + c) >>> 0, (state[3] + d) >>> 0,
    (state[4] + e) >>> 0, (state[5] + f) >>> 0, (state[6] + g) >>> 0, (state[7] + h) >>> 0,
  ];
}

function sha256Bytes(buf) {
  const len = buf.length;
  const gap = (119 - (len % 64)) % 64;
  const padded = Buffer.alloc(len + 1 + gap + 8);
  buf.copy(padded);
  padded[len] = 0x80;
  const bits = len * 8;
  padded.writeUInt32BE(Math.floor(bits / 0x100000000) >>> 0, padded.length - 8);
  padded.writeUInt32BE(bits >>> 0, padded.length - 4);
  let s = SHA_INIT.slice();
  const blk = new Uint32Array(16);
  for (let off = 0; off < padded.length; off += 64) {
    for (let i = 0; i < 16; i++) blk[i] = padded.readUInt32BE(off + i * 4);
    s = compress(s, blk);
  }
  return s;
}

function sha256WordsFrom(initState, prefixBits, words) {
  const totalBits = prefixBits + words.length * 32;
  const padded = words.slice();
  padded.push(0x80000000);
  while ((padded.length + 2) & 15) padded.push(0);
  padded.push(Math.floor(totalBits / 0x100000000) >>> 0);
  padded.push(totalBits >>> 0);
  let s = initState.slice();
  for (let off = 0; off < padded.length; off += 16) {
    s = compress(s, padded.slice(off, off + 16));
  }
  return s;
}

function sha256State8From(initState, st) {
  return compress(initState, [
    st[0], st[1], st[2], st[3], st[4], st[5], st[6], st[7],
    0x80000000, 0, 0, 0, 0, 0, 0, 768,
  ]);
}

function makeHmac(keyBuf) {
  const kw = new Uint32Array(16);
  if (keyBuf.length > 64) {
    const h = sha256Bytes(keyBuf);
    for (let i = 0; i < 8; i++) kw[i] = h[i];
  } else {
    const full = Buffer.alloc(64);
    keyBuf.copy(full);
    for (let i = 0; i < 16; i++) kw[i] = full.readUInt32BE(i * 4);
  }
  const ipadBlk = new Uint32Array(16);
  const opadBlk = new Uint32Array(16);
  for (let i = 0; i < 16; i++) {
    ipadBlk[i] = (kw[i] ^ 0x36363636) >>> 0;
    opadBlk[i] = (kw[i] ^ 0x5c5c5c5c) >>> 0;
  }
  return {
    ipad: compress(SHA_INIT, ipadBlk),
    opad: compress(SHA_INIT, opadBlk),
  };
}

function hmacWords(ctx, words) {
  const inner = sha256WordsFrom(ctx.ipad, 512, words);
  return sha256State8From(ctx.opad, inner);
}

function hmacState8(ctx, st) {
  const inner = sha256State8From(ctx.ipad, st);
  return sha256State8From(ctx.opad, inner);
}

function pbkdf2(passwordBuf, saltWords, count, dkWords) {
  const ctx = makeHmac(passwordBuf);
  const out = [];
  for (let k = 1; out.length < dkWords; k++) {
    let u = hmacWords(ctx, saltWords.concat([k >>> 0]));
    const acc = u.slice();
    for (let g = 1; g < count; g++) {
      u = hmacState8(ctx, u);
      for (let i = 0; i < 8; i++) acc[i] = (acc[i] ^ u[i]) >>> 0;
    }
    for (let i = 0; i < 8; i++) out.push(acc[i]);
  }
  return out.slice(0, dkWords);
}

function wordsToHex(words) {
  const b = Buffer.alloc(words.length * 4);
  for (let i = 0; i < words.length; i++) b.writeUInt32BE(words[i] >>> 0, i * 4);
  return b.toString("hex");
}

const passwordBytes = Buffer.from("b4db33f", "utf8");
const initialSalt = [0xbadbeefb, 0xadbeef00];
const expectedFirst = "5436c4c0d73e425a521f4a5a13e0fffe5cd957a823f435385fa0a75068a26803";

const firstDerived = pbkdf2(passwordBytes, initialSalt, 2048, 8);
const firstHex = wordsToHex(firstDerived);

let cur = firstDerived;
for (let iter = 0; iter < 59; iter++) {
  cur = pbkdf2(passwordBytes, cur, 2048, 8);
}
const finalHex = wordsToHex(cur);
const valid = firstHex === expectedFirst;
console.log(firstHex, finalHex, valid);
