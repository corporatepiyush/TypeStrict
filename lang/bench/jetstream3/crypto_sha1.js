// JetStream 3.0: SunSpider crypto-sha1 (Node twin, FIPS PUB 180-1 SHA-1).
"use strict";

function rol(num, cnt) {
  return (num << cnt) | (num >>> (32 - cnt));
}

function sha1Ft(t, b, c, d) {
  if (t < 20) return (b & c) | ((~b) & d);
  if (t < 40) return b ^ c ^ d;
  if (t < 60) return (b & c) | (b & d) | (c & d);
  return b ^ c ^ d;
}

function sha1Kt(t) {
  return t < 20 ? 1518500249 : t < 40 ? 1859775393 : t < 60 ? -1894007588 : -899497514;
}

function sha1Hex(buf) {
  const len = buf.length;
  const gap = (119 - (len % 64)) % 64;
  const padded = Buffer.alloc(len + 1 + gap + 8);
  buf.copy(padded);
  padded[len] = 0x80;
  const bits = len * 8;
  padded.writeUInt32BE(Math.floor(bits / 0x100000000) >>> 0, padded.length - 8);
  padded.writeUInt32BE(bits >>> 0, padded.length - 4);

  const w = new Int32Array(80);
  let a = 1732584193;
  let b = -271733879;
  let c = -1732584194;
  let d = 271733878;
  let e = -1009589776;

  for (let i = 0; i < padded.length; i += 64) {
    const olda = a, oldb = b, oldc = c, oldd = d, olde = e;
    for (let j = 0; j < 16; j++) w[j] = padded.readInt32BE(i + j * 4);
    for (let j = 16; j < 80; j++) w[j] = rol(w[j - 3] ^ w[j - 8] ^ w[j - 14] ^ w[j - 16], 1);
    for (let j = 0; j < 80; j++) {
      const t = (rol(a, 5) + sha1Ft(j, b, c, d) + e + w[j] + sha1Kt(j)) | 0;
      e = d;
      d = c;
      c = rol(b, 30);
      b = a;
      a = t;
    }
    a = (a + olda) | 0;
    b = (b + oldb) | 0;
    c = (c + oldc) | 0;
    d = (d + oldd) | 0;
    e = (e + olde) | 0;
  }

  const out = Buffer.alloc(20);
  out.writeInt32BE(a, 0);
  out.writeInt32BE(b, 4);
  out.writeInt32BE(c, 8);
  out.writeInt32BE(d, 12);
  out.writeInt32BE(e, 16);
  return out.toString("hex");
}

const baseText =
  "Two households, both alike in dignity,\n" +
  "In fair Verona, where we lay our scene,\n" +
  "From ancient grudge break to new mutiny,\n" +
  "Where civil blood makes civil hands unclean.\n" +
  "From forth the fatal loins of these two foes\n" +
  "A pair of star-cross'd lovers take their life;\n" +
  "Whole misadventured piteous overthrows\n" +
  "Do with their death bury their parents' strife.\n" +
  "The fearful passage of their death-mark'd love,\n" +
  "And the continuance of their parents' rage,\n" +
  "Which, but their children's end, nought could remove,\n" +
  "Is now the two hours' traffic of our stage;\n" +
  "The which if you with patient ears attend,\n" +
  "What here shall miss, our toil shall strive to mend.";

let plainText = baseText;
for (let i = 0; i < 4; i++) plainText += plainText;
const plainBytes = Buffer.from(plainText, "utf8");

const expectedAbc = "a9993e364706816aba3e25717850c26c9cd0d89d";
const expectedPlain = "2524d264def74cce2498bf112bedf00e6c0b796d";

const abcDigest = sha1Hex(Buffer.from("abc", "utf8"));
let last = "";
let matched = 0;
for (let iter = 0; iter < 1500; iter++) {
  last = sha1Hex(plainBytes);
  if (last === expectedPlain) matched++;
}
const ok = abcDigest === expectedAbc && matched === 1500;
console.log(abcDigest, last, matched, ok);
