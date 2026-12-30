// Extended crypto benchmark: RFC 2104 HMAC-SHA256 + RFC 5869 HKDF + 2,048-leaf Merkle proofs (Node twin).
"use strict";

const crypto = require("node:crypto");

const IPAD_BLOCK = Buffer.alloc(64, 0x36);
const OPAD_BLOCK = Buffer.alloc(64, 0x5c);
const ZERO_SALT32 = Buffer.alloc(32, 0);
const LEAF_PREFIX = Buffer.from([0x00]);
const NODE_PREFIX = Buffer.from([0x01]);

function sha256(buf) {
  return crypto.createHash("sha256").update(buf).digest();
}

function hmacSha256(key, data) {
  return crypto.createHmac("sha256", key).update(data).digest();
}

function xorBuf(a, b) {
  const out = Buffer.allocUnsafe(a.length);
  for (let i = 0; i < a.length; i++) out[i] = a[i] ^ b[i];
  return out;
}

function rfc2104HmacSha256(key, data) {
  const k0 = key.length > 64 ? sha256(key) : key;
  const kBlock = Buffer.alloc(64, 0);
  k0.copy(kBlock);
  const inner = sha256(Buffer.concat([xorBuf(kBlock, IPAD_BLOCK), data]));
  return sha256(Buffer.concat([xorBuf(kBlock, OPAD_BLOCK), inner]));
}

function hkdfExtract(salt, ikm) {
  return rfc2104HmacSha256(salt.length === 0 ? ZERO_SALT32 : salt, ikm);
}

function hkdfExpand(prk, info, okmLen) {
  if (prk.length < 32 || okmLen <= 0 || okmLen > 8160) {
    throw new Error("invalid hkdfExpand parameters");
  }
  const blocks = Math.ceil(okmLen / 32);
  const parts = [];
  let prev = Buffer.alloc(0);
  const counter = Buffer.allocUnsafe(1);
  for (let i = 1; i <= blocks; i++) {
    counter[0] = i;
    prev = hmacSha256(prk, Buffer.concat([prev, info, counter]));
    parts.push(prev);
  }
  return Buffer.concat(parts).subarray(0, okmLen);
}

function hashPair(left, right) {
  return sha256(Buffer.concat([NODE_PREFIX, left, right]));
}

function buildTreeLevels(leaves) {
  const levels = [leaves];
  let cur = leaves;
  while (cur.length > 1) {
    const next = new Array(cur.length / 2);
    for (let i = 0; i < cur.length; i += 2) {
      next[i / 2] = hashPair(cur[i], cur[i + 1]);
    }
    levels.push(next);
    cur = next;
  }
  return levels;
}

function generateProof(levels, leafIdx) {
  const proof = [];
  let idx = leafIdx;
  for (let lvl = 0; lvl < levels.length - 1; lvl++) {
    const isRight = idx % 2 === 0;
    const sibIdx = isRight ? idx + 1 : idx - 1;
    proof.push({ sibling: levels[lvl][sibIdx], isRight });
    idx = Math.trunc(idx / 2);
  }
  return proof;
}

function verifyProof(leaf, proof, root) {
  let cur = leaf;
  for (let i = 0; i < proof.length; i++) {
    const step = proof[i];
    cur = step.isRight ? hashPair(cur, step.sibling) : hashPair(step.sibling, cur);
  }
  return cur.equals(root);
}

const tc1Ikm = Buffer.alloc(22, 0x0b);
const tc1Salt = Buffer.from([0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a, 0x0b, 0x0c]);
const tc1Info = Buffer.from([0xf0, 0xf1, 0xf2, 0xf3, 0xf4, 0xf5, 0xf6, 0xf7, 0xf8, 0xf9]);
const expectedTc1Prk = "077709362c2e32df0ddc3f0dc47bba6390b6c73bb50f9c3122ec844ad7c2b3e5";
const expectedTc1Okm = "3cb25f25faacd57a90434f64d0362f2a2d2d0a90cf1a5a4c5db02d56ecc4c5bf34007208d5b887185865";

const tc1Prk = hkdfExtract(tc1Salt, tc1Ikm);
const hmacParity = tc1Prk.equals(hmacSha256(tc1Salt, tc1Ikm));
const tc1Okm = hkdfExpand(tc1Prk, tc1Info, 42);

const master = Buffer.from("typestrict-hkdf-merkle-root-secret-2026", "utf8");
const salt = Buffer.from("typestrict-rfc5869-salt-v1", "utf8");
const domain = Buffer.from("subkey-v1:", "utf8");
const prk = hkdfExtract(salt, master);

const leafHashes = new Array(2048);
const xorFold = Buffer.alloc(32, 0);
const idxBuf = Buffer.allocUnsafe(4);

for (let i = 0; i < 4000; i++) {
  idxBuf.writeUInt32BE(i >>> 0, 0);
  const okm = hkdfExpand(prk, Buffer.concat([domain, idxBuf]), 128);
  const tag = rfc2104HmacSha256(okm.subarray(0, 32), okm.subarray(32, 128));
  if (i < 2048) {
    leafHashes[i] = sha256(Buffer.concat([LEAF_PREFIX, tag]));
  }
  for (let b = 0; b < 32; b++) xorFold[b] ^= tag[b];
}

const levels = buildTreeLevels(leafHashes);
const root = levels[levels.length - 1][0];

let verified = 0;
for (let i = 0; i < 24000; i++) {
  const leafIdx = (i * 131 + 17) % 2048;
  const proof = generateProof(levels, leafIdx);
  if (verifyProof(leafHashes[leafIdx], proof, root)) verified++;
}

const tamperedRejected = !verifyProof(leafHashes[43], generateProof(levels, 42), root);

const prkHex = tc1Prk.toString("hex");
const okmHex = tc1Okm.toString("hex");
const valid =
  hmacParity &&
  prkHex === expectedTc1Prk &&
  okmHex === expectedTc1Okm &&
  verified === 24000 &&
  tamperedRejected;

console.log(`${prkHex} ${okmHex} ${root.toString("hex")} ${xorFold.toString("hex")} ${verified} ${valid}`);
