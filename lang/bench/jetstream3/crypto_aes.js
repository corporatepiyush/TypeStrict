// JetStream 3.0: SunSpider crypto-aes (Node twin — AES-128/256 CTR block cipher).
"use strict";

const SBOX = [
  0x63, 0x7c, 0x77, 0x7b, 0xf2, 0x6b, 0x6f, 0xc5, 0x30, 0x01, 0x67, 0x2b, 0xfe, 0xd7, 0xab, 0x76,
  0xca, 0x82, 0xc9, 0x7d, 0xfa, 0x59, 0x47, 0xf0, 0xad, 0xd4, 0xa2, 0xaf, 0x9c, 0xa4, 0x72, 0xc0,
  0xb7, 0xfd, 0x93, 0x26, 0x36, 0x3f, 0xf7, 0xcc, 0x34, 0xa5, 0xe5, 0xf1, 0x71, 0xd8, 0x31, 0x15,
  0x04, 0xc7, 0x23, 0xc3, 0x18, 0x96, 0x05, 0x9a, 0x07, 0x12, 0x80, 0xe2, 0xeb, 0x27, 0xb2, 0x75,
  0x09, 0x83, 0x2c, 0x1a, 0x1b, 0x6e, 0x5a, 0xa0, 0x52, 0x3b, 0xd6, 0xb3, 0x29, 0xe3, 0x2f, 0x84,
  0x53, 0xd1, 0x00, 0xed, 0x20, 0xfc, 0xb1, 0x5b, 0x6a, 0xcb, 0xbe, 0x39, 0x4a, 0x4c, 0x58, 0xcf,
  0xd0, 0xef, 0xaa, 0xfb, 0x43, 0x4d, 0x33, 0x85, 0x45, 0xf9, 0x02, 0x7f, 0x50, 0x3c, 0x9f, 0xa8,
  0x51, 0xa3, 0x40, 0x8f, 0x92, 0x9d, 0x38, 0xf5, 0xbc, 0xb6, 0xda, 0x21, 0x10, 0xff, 0xf3, 0xd2,
  0xcd, 0x0c, 0x13, 0xec, 0x5f, 0x97, 0x44, 0x17, 0xc4, 0xa7, 0x7e, 0x3d, 0x64, 0x5d, 0x19, 0x73,
  0x60, 0x81, 0x4f, 0xdc, 0x22, 0x2a, 0x90, 0x88, 0x46, 0xee, 0xb8, 0x14, 0xde, 0x5e, 0x0b, 0xdb,
  0xe0, 0x32, 0x3a, 0x0a, 0x49, 0x06, 0x24, 0x5c, 0xc2, 0xd3, 0xac, 0x62, 0x91, 0x95, 0xe4, 0x79,
  0xe7, 0xc8, 0x37, 0x6d, 0x8d, 0xd5, 0x4e, 0xa9, 0x6c, 0x56, 0xf4, 0xea, 0x65, 0x7a, 0xae, 0x08,
  0xba, 0x78, 0x25, 0x2e, 0x1c, 0xa6, 0xb4, 0xc6, 0xe8, 0xdd, 0x74, 0x1f, 0x4b, 0xbd, 0x8b, 0x8a,
  0x70, 0x3e, 0xb5, 0x66, 0x48, 0x03, 0xf6, 0x0e, 0x61, 0x35, 0x57, 0xb9, 0x86, 0xc1, 0x1d, 0x9e,
  0xe1, 0xf8, 0x98, 0x11, 0x69, 0xd9, 0x8e, 0x94, 0x9b, 0x1e, 0x87, 0xe9, 0xce, 0x55, 0x28, 0xdf,
  0x8c, 0xa1, 0x89, 0x0d, 0xbf, 0xe6, 0x42, 0x68, 0x41, 0x99, 0x2d, 0x0f, 0xb0, 0x54, 0xbb, 0x16,
];

const RCON = [0x00, 0x01, 0x02, 0x04, 0x08, 0x10, 0x20, 0x40, 0x80, 0x1b, 0x36];

function keyExpansion(key) {
  const nk = key.length >> 2;
  const nr = nk + 6;
  const totalWords = 4 * (nr + 1);
  const w = new Uint8Array(totalWords * 4);
  for (let i = 0; i < key.length; i++) w[i] = key[i];
  for (let i = nk; i < totalWords; i++) {
    const prev = (i - 1) * 4;
    const back = (i - nk) * 4;
    let t0 = w[prev], t1 = w[prev + 1], t2 = w[prev + 2], t3 = w[prev + 3];
    const rem = i % nk;
    if (rem === 0) {
      const u0 = SBOX[t1] ^ RCON[(i / nk) | 0];
      const u1 = SBOX[t2];
      const u2 = SBOX[t3];
      const u3 = SBOX[t0];
      t0 = u0; t1 = u1; t2 = u2; t3 = u3;
    } else if (nk > 6 && rem === 4) {
      t0 = SBOX[t0]; t1 = SBOX[t1]; t2 = SBOX[t2]; t3 = SBOX[t3];
    }
    const dst = i * 4;
    w[dst] = w[back] ^ t0;
    w[dst + 1] = w[back + 1] ^ t1;
    w[dst + 2] = w[back + 2] ^ t2;
    w[dst + 3] = w[back + 3] ^ t3;
  }
  return w;
}

function xtime(a) {
  return (a & 0x80) ? ((a << 1) ^ 0x11b) : (a << 1);
}

function cipher(input, w) {
  const nr = (w.length >> 4) - 1;
  const s = new Uint8Array(16);
  for (let i = 0; i < 16; i++) s[(i & 3) * 4 + (i >> 2)] = input[i];

  for (let i = 0; i < 16; i++) s[i] ^= w[(i & 3) * 4 + (i >> 2)];

  for (let round = 1; round < nr; round++) {
    for (let i = 0; i < 16; i++) s[i] = SBOX[s[i]];
    let t = s[4]; s[4] = s[5]; s[5] = s[6]; s[6] = s[7]; s[7] = t;
    t = s[8]; let t2 = s[9]; s[8] = s[10]; s[9] = s[11]; s[10] = t; s[11] = t2;
    t = s[15]; s[15] = s[14]; s[14] = s[13]; s[13] = s[12]; s[12] = t;
    for (let c = 0; c < 4; c++) {
      const a0 = s[c], a1 = s[4 + c], a2 = s[8 + c], a3 = s[12 + c];
      const b0 = xtime(a0), b1 = xtime(a1), b2 = xtime(a2), b3 = xtime(a3);
      s[c] = b0 ^ a1 ^ b1 ^ a2 ^ a3;
      s[4 + c] = a0 ^ b1 ^ a2 ^ b2 ^ a3;
      s[8 + c] = a0 ^ a1 ^ b2 ^ a3 ^ b3;
      s[12 + c] = a0 ^ b0 ^ a1 ^ a2 ^ b3;
    }
    const base = round * 16;
    for (let i = 0; i < 16; i++) s[i] ^= w[base + (i & 3) * 4 + (i >> 2)];
  }

  for (let i = 0; i < 16; i++) s[i] = SBOX[s[i]];
  let t = s[4]; s[4] = s[5]; s[5] = s[6]; s[6] = s[7]; s[7] = t;
  t = s[8]; let t2 = s[9]; s[8] = s[10]; s[9] = s[11]; s[10] = t; s[11] = t2;
  t = s[15]; s[15] = s[14]; s[14] = s[13]; s[13] = s[12]; s[12] = t;
  const base = nr * 16;
  for (let i = 0; i < 16; i++) s[i] ^= w[base + (i & 3) * 4 + (i >> 2)];

  const out = new Uint8Array(16);
  for (let i = 0; i < 16; i++) out[i] = s[(i & 3) * 4 + (i >> 2)];
  return out;
}

function deriveKey(passwordBuf, nBits) {
  const nBytes = nBits >> 3;
  const pwBytes = new Uint8Array(nBytes);
  for (let i = 0; i < nBytes; i++) pwBytes[i] = i < passwordBuf.length ? passwordBuf[i] : 0;
  const raw = cipher(pwBytes.subarray(0, 16), keyExpansion(pwBytes));
  if (nBytes <= 16) return raw;
  const key = new Uint8Array(nBytes);
  key.set(raw, 0);
  key.set(raw.subarray(0, nBytes - 16), 16);
  return key;
}

function aesEncryptCtr(plaintext, password, nBits, nonce) {
  const keySchedule = keyExpansion(deriveKey(password, nBits));
  const len = plaintext.length;
  const blockCount = Math.ceil(len / 16);
  const ctr = new Uint8Array(16);
  const nLo = nonce >>> 0;
  const nHi = Math.floor(nonce / 0x100000000) >>> 0;
  for (let i = 0; i < 4; i++) ctr[i] = (nLo >>> (i * 8)) & 0xff;
  for (let i = 0; i < 4; i++) ctr[4 + i] = (nHi >>> (i * 8)) & 0xff;

  const out = Buffer.alloc(len + 8);
  for (let i = 0; i < 8; i++) out[i] = ctr[i];

  for (let b = 0; b < blockCount; b++) {
    for (let c = 0; c < 4; c++) ctr[15 - c] = (b >>> (c * 8)) & 0xff;
    for (let c = 0; c < 4; c++) ctr[11 - c] = 0;
    const ks = cipher(ctr, keySchedule);
    const off = b * 16;
    const bl = Math.min(16, len - off);
    for (let i = 0; i < bl; i++) out[8 + off + i] = plaintext[off + i] ^ ks[i];
  }
  return out;
}

function aesDecryptCtr(ciphertext, password, nBits) {
  const keySchedule = keyExpansion(deriveKey(password, nBits));
  const len = ciphertext.length - 8;
  const blockCount = Math.ceil(len / 16);
  const ctr = new Uint8Array(16);
  for (let i = 0; i < 8; i++) ctr[i] = ciphertext[i];

  const out = Buffer.alloc(len);
  for (let b = 0; b < blockCount; b++) {
    for (let c = 0; c < 4; c++) ctr[15 - c] = (b >>> (c * 8)) & 0xff;
    for (let c = 0; c < 4; c++) ctr[11 - c] = 0;
    const ks = cipher(ctr, keySchedule);
    const off = b * 16;
    const bl = Math.min(16, len - off);
    for (let i = 0; i < bl; i++) out[off + i] = ciphertext[8 + off + i] ^ ks[i];
  }
  return out;
}

const fipsPt = new Uint8Array(16);
for (let i = 0; i < 16; i++) fipsPt[i] = i * 17;
const fipsKey128 = new Uint8Array(16);
for (let i = 0; i < 16; i++) fipsKey128[i] = i;
const fipsKey256 = new Uint8Array(32);
for (let i = 0; i < 32; i++) fipsKey256[i] = i;

const fips128Hex = Buffer.from(cipher(fipsPt, keyExpansion(fipsKey128))).toString("hex");
const fips256Hex = Buffer.from(cipher(fipsPt, keyExpansion(fipsKey256))).toString("hex");

const plainText =
  "ROMEO: But, soft! what light through yonder window breaks?\n" +
  "It is the east, and Juliet is the sun.\n" +
  "Arise, fair sun, and kill the envious moon,\n" +
  "Who is already sick and pale with grief,\n" +
  "That thou her maid art far more fair than she:\n" +
  "Be not her maid, since she is envious;\n" +
  "Her vestal livery is but sick and green\n" +
  "And none but fools do wear it; cast it off.\n" +
  "It is my lady, O, it is my love!\n" +
  "O, that she knew she were!\n" +
  "She speaks yet she says nothing: what of that?\n" +
  "Her eye discourses; I will answer it.\n" +
  "I am too bold, 'tis not to me she speaks:\n" +
  "Two of the fairest stars in all the heaven,\n" +
  "Having some business, do entreat her eyes\n" +
  "To twinkle in their spheres till they return.\n" +
  "What if her eyes were there, they in her head?\n" +
  "The brightness of her cheek would shame those stars,\n" +
  "As daylight doth a lamp; her eyes in heaven\n" +
  "Would through the airy region stream so bright\n" +
  "That birds would sing and think it were not night.\n" +
  "See, how she leans her cheek upon her hand!\n" +
  "O, that I were a glove upon that hand,\n" +
  "That I might touch that cheek!\n" +
  "JULIET: Ay me!\n" +
  "ROMEO: She speaks:\n" +
  "O, speak again, bright angel! for thou art\n" +
  "As glorious to this night, being o'er my head\n" +
  "As is a winged messenger of heaven\n" +
  "Unto the white-upturned wondering eyes\n" +
  "Of mortals that fall back to gaze on him\n" +
  "When he bestrides the lazy-pacing clouds\n" +
  "And sails upon the bosom of the air.";

const plainBytes = Buffer.from(plainText, "utf8");
const passwordBytes = Buffer.from("O Romeo, Romeo! wherefore art thou Romeo?", "utf8");

function xorSample(b) {
  return (b[8] ^ (b[100] << 8) ^ (b[500] << 16) ^ (b[b.length - 1] << 24)) >>> 0;
}

let matched = 0;
let checksum = 0;
let firstPrefix = "";
for (let iter = 0; iter < 400; iter++) {
  const nonce = 1700000000000 + iter;
  const ct256 = aesEncryptCtr(plainBytes, passwordBytes, 256, nonce);
  const pt256 = aesDecryptCtr(ct256, passwordBytes, 256);
  const ct128 = aesEncryptCtr(plainBytes, passwordBytes, 128, nonce);
  const pt128 = aesDecryptCtr(ct128, passwordBytes, 128);
  if (pt256.equals(plainBytes) && pt128.equals(plainBytes)) matched++;
  checksum = (checksum ^ xorSample(ct256) ^ xorSample(ct128)) >>> 0;
  if (iter === 0) firstPrefix = ct256.subarray(0, 24).toString("hex");
}

const valid =
  fips128Hex === "69c4e0d86a7b0430d8cdb78070b4c55a" &&
  fips256Hex === "8ea2b7ca516745bfeafc49904b496089" &&
  matched === 400;

console.log(fips128Hex, fips256Hex, firstPrefix, checksum, matched, valid);
