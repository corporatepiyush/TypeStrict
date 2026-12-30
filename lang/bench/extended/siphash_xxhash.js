// Extended crypto/non-crypto benchmark: 5-algorithm multi-hash engine (Node twin).
"use strict";

const MASK64 = 0xffffffffffffffffn;

function rotl64(x, n) {
  return ((x << n) | (x >> (64n - n))) & MASK64;
}

function rotl32(x, n) {
  return ((x << n) | (x >>> (32 - n))) >>> 0;
}

// ---- 1. SipHash-2-4 ----
const SIP_C0 = 0x736f6d6570736575n;
const SIP_C1 = 0x646f72616e646f6dn;
const SIP_C2 = 0x6c7967656e657261n;
const SIP_C3 = 0x7465646279746573n;

function sipHash24(k0, k1, data) {
  let v0 = k0 ^ SIP_C0;
  let v1 = k1 ^ SIP_C1;
  let v2 = k0 ^ SIP_C2;
  let v3 = k1 ^ SIP_C3;

  const len = data.length;
  const endFull = len - (len % 8);
  for (let off = 0; off < endFull; off += 8) {
    const m = data.readBigUInt64LE(off);
    v3 ^= m;
    for (let r = 0; r < 2; r++) {
      v0 = (v0 + v1) & MASK64; v1 = rotl64(v1, 13n) ^ v0; v0 = rotl64(v0, 32n);
      v2 = (v2 + v3) & MASK64; v3 = rotl64(v3, 16n) ^ v2;
      v0 = (v0 + v3) & MASK64; v3 = rotl64(v3, 21n) ^ v0;
      v2 = (v2 + v1) & MASK64; v1 = rotl64(v1, 17n) ^ v2; v2 = rotl64(v2, 32n);
    }
    v0 ^= m;
  }

  let b = BigInt(len & 0xff) << 56n;
  for (let off = endFull, shift = 0n; off < len; off++, shift += 8n) {
    b |= BigInt(data[off]) << shift;
  }
  v3 ^= b;
  for (let r = 0; r < 2; r++) {
    v0 = (v0 + v1) & MASK64; v1 = rotl64(v1, 13n) ^ v0; v0 = rotl64(v0, 32n);
    v2 = (v2 + v3) & MASK64; v3 = rotl64(v3, 16n) ^ v2;
    v0 = (v0 + v3) & MASK64; v3 = rotl64(v3, 21n) ^ v0;
    v2 = (v2 + v1) & MASK64; v1 = rotl64(v1, 17n) ^ v2; v2 = rotl64(v2, 32n);
  }
  v0 ^= b;

  v2 ^= 0xffn;
  for (let r = 0; r < 4; r++) {
    v0 = (v0 + v1) & MASK64; v1 = rotl64(v1, 13n) ^ v0; v0 = rotl64(v0, 32n);
    v2 = (v2 + v3) & MASK64; v3 = rotl64(v3, 16n) ^ v2;
    v0 = (v0 + v3) & MASK64; v3 = rotl64(v3, 21n) ^ v0;
    v2 = (v2 + v1) & MASK64; v1 = rotl64(v1, 17n) ^ v2; v2 = rotl64(v2, 32n);
  }
  return v0 ^ v1 ^ v2 ^ v3;
}

// ---- 2. xxHash64 ----
const XX_P1 = 0x9e3779b185ebca87n;
const XX_P2 = 0xc2b2ae3d27d4eb4fn;
const XX_P3 = 0x165667b19e3779f9n;
const XX_P4 = 0x85ebca77c2b2ae63n;
const XX_P5 = 0x27d4eb2f165667c5n;

function xxRound(acc, inp) {
  return (rotl64((acc + ((inp * XX_P2) & MASK64)) & MASK64, 31n) * XX_P1) & MASK64;
}

function xxMerge(acc, val) {
  return ((((acc ^ xxRound(0n, val)) * XX_P1) & MASK64) + XX_P4) & MASK64;
}

function xxHash64(data, seed) {
  const len = data.length;
  let h;
  let off = 0;

  if (len >= 32) {
    let v1 = (seed + XX_P1 + XX_P2) & MASK64;
    let v2 = (seed + XX_P2) & MASK64;
    let v3 = seed;
    let v4 = (seed - XX_P1) & MASK64;
    const limit = len - 32;
    while (off <= limit) {
      v1 = xxRound(v1, data.readBigUInt64LE(off));
      v2 = xxRound(v2, data.readBigUInt64LE(off + 8));
      v3 = xxRound(v3, data.readBigUInt64LE(off + 16));
      v4 = xxRound(v4, data.readBigUInt64LE(off + 24));
      off += 32;
    }
    h = (rotl64(v1, 1n) + rotl64(v2, 7n) + rotl64(v3, 12n) + rotl64(v4, 18n)) & MASK64;
    h = xxMerge(h, v1);
    h = xxMerge(h, v2);
    h = xxMerge(h, v3);
    h = xxMerge(h, v4);
  } else {
    h = (seed + XX_P5) & MASK64;
  }

  h = (h + BigInt(len)) & MASK64;

  while (off + 8 <= len) {
    const k1 = xxRound(0n, data.readBigUInt64LE(off));
    h = ((((rotl64(h ^ k1, 27n) * XX_P1) & MASK64) + XX_P4) & MASK64);
    off += 8;
  }
  if (off + 4 <= len) {
    h = ((((rotl64(h ^ ((BigInt(data.readUInt32LE(off)) * XX_P1) & MASK64), 23n) * XX_P2) & MASK64) + XX_P3) & MASK64);
    off += 4;
  }
  while (off < len) {
    h = (rotl64(h ^ ((BigInt(data[off]) * XX_P5) & MASK64), 11n) * XX_P1) & MASK64;
    off++;
  }

  h ^= h >> 33n;
  h = (h * XX_P2) & MASK64;
  h ^= h >> 29n;
  h = (h * XX_P3) & MASK64;
  h ^= h >> 32n;
  return h;
}

// ---- 3. Murmur3-32 ----
function murmur3_32(data, seed) {
  const len = data.length;
  const endFull = len - (len % 4);
  let h = seed >>> 0;
  for (let off = 0; off < endFull; off += 4) {
    let k = data.readUInt32LE(off);
    k = Math.imul(k, 0xcc9e2d51) >>> 0;
    k = rotl32(k, 15);
    k = Math.imul(k, 0x1b873593) >>> 0;
    h = (h ^ k) >>> 0;
    h = rotl32(h, 13);
    h = (Math.imul(h, 5) + 0xe6546b64) >>> 0;
  }
  if (endFull < len) {
    let k1 = 0;
    for (let off = endFull, shift = 0; off < len; off++, shift += 8) {
      k1 |= data[off] << shift;
    }
    k1 = Math.imul(k1 >>> 0, 0xcc9e2d51) >>> 0;
    k1 = rotl32(k1, 15);
    k1 = Math.imul(k1, 0x1b873593) >>> 0;
    h = (h ^ k1) >>> 0;
  }
  h = (h ^ len) >>> 0;
  h = Math.imul(h ^ (h >>> 16), 0x85ebca6b) >>> 0;
  h = Math.imul(h ^ (h >>> 13), 0xc2b2ae35) >>> 0;
  return (h ^ (h >>> 16)) >>> 0;
}

// ---- 4. CRC32C ----
const CRC_TABLE = new Uint32Array(256);
for (let i = 0; i < 256; i++) {
  let c = i >>> 0;
  for (let b = 0; b < 8; b++) {
    c = (c & 1) ? ((c >>> 1) ^ 0x82f63b78) >>> 0 : (c >>> 1);
  }
  CRC_TABLE[i] = c;
}

function crc32c(data) {
  let crc = 0xffffffff;
  for (let i = 0; i < data.length; i++) {
    crc = (CRC_TABLE[(crc ^ data[i]) & 0xff] ^ (crc >>> 8)) >>> 0;
  }
  return (crc ^ 0xffffffff) >>> 0;
}

// ---- 5. FNV-1a-64 ----
const FNV_OFFSET = 0xcbf29ce484222325n;
const FNV_PRIME = 0x00000100000001b3n;

function fnv1a64(data) {
  let h = FNV_OFFSET;
  for (let i = 0; i < data.length; i++) {
    h = ((h ^ BigInt(data[i])) * FNV_PRIME) & MASK64;
  }
  return h;
}

// ---- Key derivation ----
const rawMaster = Buffer.from("typestrict-multihash-master-key-2026", "utf8");
const sessionK0 = fnv1a64(rawMaster) ^ 0x13579bdf2468ace0n;
const sessionK1 = xxHash64(rawMaster, 0x9e3779b97f4a7c15n) ^ 0xfedcba9876543210n;

// ---- Self-test vectors ----
const sipMsg = Buffer.allocUnsafe(15);
for (let i = 0; i < 15; i++) sipMsg[i] = i;
const vectorsOk =
  sipHash24(0x0706050403020100n, 0x0f0e0d0c0b0a0908n, sipMsg) === 0xa129ca6149be45e5n &&
  xxHash64(Buffer.from("abc", "utf8"), 0n) === 0x44bc2cf5ad770999n &&
  murmur3_32(Buffer.from("abc", "utf8"), 0) === 0xb3dd93fa &&
  crc32c(Buffer.from("123456789", "utf8")) === 0xe3069283 &&
  fnv1a64(Buffer.from("foobar", "utf8")) === 0x85944171f73967e8n;

// ---- Corpus & 6,000 payloads + Merkle tree ----
const CORPUS_LEN = 16384;
const corpus = Buffer.allocUnsafe(CORPUS_LEN);
for (let i = 0; i < CORPUS_LEN; i++) {
  corpus[i] = (i * 73 + Math.trunc(i / 13) * 29 + 17) & 0xff;
}

const KEY_STEP = 0x9e3779b97f4a7c15n;

function hashPayload(payload, idx) {
  const idxB = BigInt(idx);
  const pk0 = sessionK0 ^ ((idxB * KEY_STEP) & MASK64);
  const pk1 = (sessionK1 + idxB) & MASK64;
  const sip = sipHash24(pk0, pk1, payload);
  const xxh = xxHash64(payload, idxB);
  const mm3 = murmur3_32(payload, idx >>> 0);
  const crc = crc32c(payload);
  const fnv = fnv1a64(payload);
  const leaf = Buffer.allocUnsafe(32);
  leaf.writeBigUInt64BE(sip, 0);
  leaf.writeBigUInt64BE(xxh, 8);
  leaf.writeUInt32BE(mm3, 16);
  leaf.writeUInt32BE(crc, 20);
  leaf.writeBigUInt64BE(fnv, 24);
  return { leaf, sip, xxh, mm3, crc, fnv };
}

const stats = new Map();
function bump(k) {
  stats.set(k, (stats.get(k) || 0) + 1);
}

let nodes = new Array(6000);
for (let i = 0; i < 6000; i++) {
  const len = i % 10 === 0 ? 8 + (i % 23) : 768 + ((i * 389) % 1792);
  const off = (i * 53 + (i % 7) * 13) % 13000;
  const payload = corpus.subarray(off, off + len);
  const r = hashPayload(payload, i);
  nodes[i] = r.leaf;
  bump("payloads");
  if (len >= 32) bump("striped_xxh");
  if ((r.sip & 1n) === 1n) bump("sip_odd");
  if ((r.xxh & 1n) === 1n) bump("xxh_odd");
  if ((r.mm3 & 1) === 1) bump("mm3_odd");
  if ((r.crc & 1) === 1) bump("crc_odd");
  if ((r.fnv & 1n) === 1n) bump("fnv_odd");
}

let level = 0;
const pairBuf = Buffer.allocUnsafe(64);
while (nodes.length > 1) {
  const next = [];
  for (let i = 0; i < nodes.length; i += 2) {
    const left = nodes[i];
    const right = i + 1 < nodes.length ? nodes[i + 1] : left;
    left.copy(pairBuf, 0);
    right.copy(pairBuf, 32);
    next.push(hashPayload(pairBuf, level * 100000 + i).leaf);
  }
  nodes = next;
  level++;
}
stats.set("merkle_levels", level);

const summary = Array.from(stats.entries())
  .sort((a, b) => (a[0] < b[0] ? -1 : a[0] > b[0] ? 1 : 0))
  .map(([k, v]) => `${k}=${v}`)
  .join(",");

console.log(nodes[0].toString("hex"), vectorsOk, summary);
