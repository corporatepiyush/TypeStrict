// JetStream 3.0: SunSpider crypto-aes (AES-128/256 CTR block cipher).

const sbox = list<Int>(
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
);

const rcon = list<Int>(0x00, 0x01, 0x02, 0x04, 0x08, 0x10, 0x20, 0x40, 0x80, 0x1b, 0x36);

const copyKeyInit = (w: List<Int>, key: List<Int>, n: Int, i: Int): List<Int> =>
  i < n ? copyKeyInit(w.set(i, key.at(i)), key, n, i + 1) : w;

const expandKeyLoop = (w: List<Int>, nk: Int, totalWords: Int, i: Int): List<Int> => {
  const prev = (i - 1) * 4;
  const back = (i - nk) * 4;
  const t0 = i < totalWords ? w.at(prev) : 0;
  const t1 = i < totalWords ? w.at(prev + 1) : 0;
  const t2 = i < totalWords ? w.at(prev + 2) : 0;
  const t3 = i < totalWords ? w.at(prev + 3) : 0;
  const nkNz = nk.nonZero().orElse(4);
  const rem = i % nkNz;
  const isMul = rem === 0;
  const isSub = nk > 6 && rem === 4;
  const u0 = isMul ? sbox.at(t1).xor(rcon.at(i < totalWords ? i / nkNz : 0)) : isSub ? sbox.at(t0) : t0;
  const u1 = isMul ? sbox.at(t2) : isSub ? sbox.at(t1) : t1;
  const u2 = isMul ? sbox.at(t3) : isSub ? sbox.at(t2) : t2;
  const u3 = isMul ? sbox.at(t0) : isSub ? sbox.at(t3) : t3;
  const dst = i * 4;
  const b0 = i < totalWords ? w.at(back) : 0;
  const b1 = i < totalWords ? w.at(back + 1) : 0;
  const b2 = i < totalWords ? w.at(back + 2) : 0;
  const b3 = i < totalWords ? w.at(back + 3) : 0;
  return i < totalWords
    ? expandKeyLoop(
        w.set(dst, b0.xor(u0))
         .set(dst + 1, b1.xor(u1))
         .set(dst + 2, b2.xor(u2))
         .set(dst + 3, b3.xor(u3)),
        nk,
        totalWords,
        i + 1,
      )
    : w;
};

const keyExpansion = (key: List<Int>): List<Int> => {
  const nk = key.len() / 4;
  const nr = nk + 6;
  const totalWords = 4 * (nr + 1);
  const w0 = copyKeyInit(filled((totalWords * 4).natural().orElse(0), 0), key, key.len(), 0);
  return expandKeyLoop(w0, nk, totalWords, nk);
};

const xtime = (a: Int): Int =>
  a.and(0x80) !== 0 ? a.shiftLeft(1).xor(0x11b) : a.shiftLeft(1);

// 4x4 state stored row-major: state[r * 4 + c].
const subBytesLoop = (s: List<Int>, i: Int): List<Int> =>
  i < 16 ? subBytesLoop(s.set(i, sbox.at(s.at(i))), i + 1) : s;

const shiftRows = (s: List<Int>): List<Int> => {
  const s4 = s.at(4); const s5 = s.at(5); const s6 = s.at(6); const s7 = s.at(7);
  const s8 = s.at(8); const s9 = s.at(9); const s10 = s.at(10); const s11 = s.at(11);
  const s12 = s.at(12); const s13 = s.at(13); const s14 = s.at(14); const s15 = s.at(15);
  return s
    .set(4, s5).set(5, s6).set(6, s7).set(7, s4)
    .set(8, s10).set(9, s11).set(10, s8).set(11, s9)
    .set(12, s15).set(13, s12).set(14, s13).set(15, s14);
};

const mixColumnsLoop = (s: List<Int>, c: Int): List<Int> => {
  const a0 = c < 4 ? s.at(c) : 0;
  const a1 = c < 4 ? s.at(4 + c) : 0;
  const a2 = c < 4 ? s.at(8 + c) : 0;
  const a3 = c < 4 ? s.at(12 + c) : 0;
  const b0 = xtime(a0);
  const b1 = xtime(a1);
  const b2 = xtime(a2);
  const b3 = xtime(a3);
  return c < 4
    ? mixColumnsLoop(
        s.set(c, b0.xor(a1).xor(b1).xor(a2).xor(a3))
         .set(4 + c, a0.xor(b1).xor(a2).xor(b2).xor(a3))
         .set(8 + c, a0.xor(a1).xor(b2).xor(a3).xor(b3))
         .set(12 + c, a0.xor(b0).xor(a1).xor(a2).xor(b3)),
        c + 1,
      )
    : s;
};

const addRoundKeyLoop = (s: List<Int>, w: List<Int>, base: Int, i: Int): List<Int> => {
  const r = i.shiftRight(2);
  const c = i.and(3);
  return i < 16
    ? addRoundKeyLoop(s.set(i, s.at(i).xor(w.at(base + c * 4 + r))), w, base, i + 1)
    : s;
};

const cipherRounds = (s: List<Int>, w: List<Int>, round: Int, nr: Int): List<Int> =>
  round < nr
    ? cipherRounds(
        addRoundKeyLoop(mixColumnsLoop(shiftRows(subBytesLoop(s, 0)), 0), w, round * 16, 0),
        w,
        round + 1,
        nr,
      )
    : s;

const loadStateLoop = (s: List<Int>, input: List<Int>, i: Int): List<Int> =>
  i < 16 ? loadStateLoop(s.set(i.and(3) * 4 + i.shiftRight(2), input.at(i)), input, i + 1) : s;

const unloadStateLoop = (out: List<Int>, s: List<Int>, i: Int): List<Int> =>
  i < 16 ? unloadStateLoop(out.set(i, s.at(i.and(3) * 4 + i.shiftRight(2))), s, i + 1) : out;

const cipher = (input: List<Int>, w: List<Int>): List<Int> => {
  const nr = w.len() / 16 - 1;
  const s0 = addRoundKeyLoop(loadStateLoop(filled(16, 0), input, 0), w, 0, 0);
  const sMid = cipherRounds(s0, w, 1, nr);
  const sFinal = addRoundKeyLoop(shiftRows(subBytesLoop(sMid, 0)), w, nr * 16, 0);
  return unloadStateLoop(filled(16, 0), sFinal, 0);
};

// SunSpider key derivation from password bytes.
const deriveKey = (password: Bytes, nBits: Int): List<Int> => {
  const nBytes = nBits / 8;
  const pwBytes = generate(nBytes.natural().orElse(0), (i) => password.at(i).orElse(0));
  const raw = cipher(pwBytes.take(16), keyExpansion(pwBytes));
  return nBytes > 16 ? raw.concat(raw.take(nBytes - 16)) : raw;
};

const makeNonceBlock = (nonce: Int): List<Int> =>
  generate(16, (i) => (i < 8 ? nonce.shiftRight(i * 8).and(0xff) : 0));

const setBlockCounter = (ctr: List<Int>, b: Int): List<Int> =>
  ctr
    .set(8, b.shiftRight(56).and(0xff))
    .set(9, b.shiftRight(48).and(0xff))
    .set(10, b.shiftRight(40).and(0xff))
    .set(11, b.shiftRight(32).and(0xff))
    .set(12, b.shiftRight(24).and(0xff))
    .set(13, b.shiftRight(16).and(0xff))
    .set(14, b.shiftRight(8).and(0xff))
    .set(15, b.and(0xff));

const xorBlockToBytes = (
  src: Bytes,
  srcOffset: Int,
  keystream: List<Int>,
  out: List<Byte>,
  outOffset: Int,
  blockLen: Int,
  i: Int,
): List<Byte> =>
  i < blockLen
    ? xorBlockToBytes(
        src,
        srcOffset,
        keystream,
        out.set(outOffset + i, src.at(srcOffset + i).orElse(0).xor(keystream.at(i)).toByteWrapping()),
        outOffset,
        blockLen,
        i + 1,
      )
    : out;

const ctrBlocksLoop = (
  src: Bytes,
  srcBase: Int,
  dataLen: Int,
  ctr: List<Int>,
  keySchedule: List<Int>,
  out: List<Byte>,
  outBase: Int,
  b: Int,
  blockCount: Int,
): List<Byte> => {
  const updatedCtr = b < blockCount ? setBlockCounter(ctr, b) : ctr;
  const keystream = b < blockCount ? cipher(updatedCtr, keySchedule) : ctr;
  const offset = b * 16;
  const rem = dataLen - offset;
  const blockLen = rem < 16 ? rem : 16;
  return b < blockCount
    ? ctrBlocksLoop(
        src,
        srcBase,
        dataLen,
        updatedCtr,
        keySchedule,
        xorBlockToBytes(src, srcBase + offset, keystream, out, outBase + offset, blockLen, 0),
        outBase,
        b + 1,
        blockCount,
      )
    : out;
};

const writeNonceHeader = (out: List<Byte>, ctr: List<Int>, i: Int): List<Byte> =>
  i < 8 ? writeNonceHeader(out.set(i, ctr.at(i).toByteWrapping()), ctr, i + 1) : out;

const zeroByte: Byte = 0;

const aesEncryptCtr = (plaintext: Bytes, password: Bytes, nBits: Int, nonce: Int): Bytes => {
  const keySchedule = keyExpansion(deriveKey(password, nBits));
  const len = plaintext.length();
  const blockCount = (len + 15) / 16;
  const ctr = makeNonceBlock(nonce);
  const outInit = writeNonceHeader(filled((len + 8).natural().orElse(0), zeroByte), ctr, 0);
  return packBytes(ctrBlocksLoop(plaintext, 0, len, ctr, keySchedule, outInit, 8, 0, blockCount));
};

const aesDecryptCtr = (ciphertext: Bytes, password: Bytes, nBits: Int): Bytes => {
  const keySchedule = keyExpansion(deriveKey(password, nBits));
  const len = ciphertext.length() - 8;
  const blockCount = (len + 15) / 16;
  const ctr = generate(16, (i) => (i < 8 ? ciphertext.at(i).orElse(0) : 0));
  const outInit = filled(len.natural().orElse(0), zeroByte);
  return packBytes(ctrBlocksLoop(ciphertext, 8, len, ctr, keySchedule, outInit, 0, 0, blockCount));
};

const listToHex = (xs: List<Int>): string =>
  packBytes(xs.map((v) => v.toByteWrapping())).hex();

// FIPS-197 Appendix C.1 (AES-128) & C.3 (AES-256) block test vectors.
const fipsPt = generate(16, (i) => i * 17);
const fipsKey128 = generate(16, (i) => i);
const fipsKey256 = generate(32, (i) => i);
const fips128Hex = listToHex(cipher(fipsPt, keyExpansion(fipsKey128)));
const fips256Hex = listToHex(cipher(fipsPt, keyExpansion(fipsKey256)));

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

const plainBytes = utf8(plainText);
const passwordBytes = utf8("O Romeo, Romeo! wherefore art thou Romeo?");

const xorSample = (b: Bytes): Int =>
  b.at(8).orElse(0)
   .xor(b.at(100).orElse(0).shiftLeft(8))
   .xor(b.at(500).orElse(0).shiftLeft(16))
   .xor(b.at(b.length() - 1).orElse(0).shiftLeft(24));

type AesAcc = { readonly matched: Int; readonly checksum: Int; readonly firstPrefix: string };

const stepBench = (iter: Int, acc: AesAcc): AesAcc => {
  const nonce = 1700000000000 + iter;
  const ct256 = aesEncryptCtr(plainBytes, passwordBytes, 256, nonce);
  const pt256 = aesDecryptCtr(ct256, passwordBytes, 256);
  const ct128 = aesEncryptCtr(plainBytes, passwordBytes, 128, nonce);
  const pt128 = aesDecryptCtr(ct128, passwordBytes, 128);
  const okBoth = pt256 === plainBytes && pt128 === plainBytes;
  return {
    matched: okBoth ? acc.matched + 1 : acc.matched,
    checksum: acc.checksum.xor(xorSample(ct256)).xor(xorSample(ct128)),
    firstPrefix: iter === 0 ? ct256.slice(0, 24).hex() : acc.firstPrefix,
  };
};

const bench = (iter: Int, total: Int, acc: AesAcc): AesAcc =>
  iter < total ? bench(iter + 1, total, stepBench(iter, acc)) : acc;

const res = bench(0, 400, { matched: 0, checksum: 0, firstPrefix: "" });
const valid =
  fips128Hex === "69c4e0d86a7b0430d8cdb78070b4c55a" &&
  fips256Hex === "8ea2b7ca516745bfeafc49904b496089" &&
  res.matched === 400;

export const main: Main = print(fips128Hex, fips256Hex, res.firstPrefix, res.checksum, res.matched, valid);
