// JetStream 3.0: SeaMonster stanford-crypto-pbkdf2 (SJCL pure-language SHA-256 + HMAC + PBKDF2).
type U32 = Integer<"u32">;

const zeroU32: U32 = 0;
const padBitU32: U32 = 0x80000000;
const ipadXor: U32 = 0x36363636;
const opadXor: U32 = 0x5c5c5c5c;

const kTable = list<U32>(
  0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4, 0xab1c5ed5,
  0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe, 0x9bdc06a7, 0xc19bf174,
  0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f, 0x4a7484aa, 0x5cb0a9dc, 0x76f988da,
  0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7, 0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967,
  0x27b70a85, 0x2e1b2138, 0x4d2c6dfc, 0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85,
  0xa2bfe8a1, 0xa81a664b, 0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070,
  0x19a4c116, 0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
  0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7, 0xc67178f2,
);

type ShaState = {
  readonly h0: U32; readonly h1: U32; readonly h2: U32; readonly h3: U32;
  readonly h4: U32; readonly h5: U32; readonly h6: U32; readonly h7: U32;
};

const shaInit: ShaState = {
  h0: 0x6a09e667, h1: 0xbb67ae85, h2: 0x3c6ef372, h3: 0xa54ff53a,
  h4: 0x510e527f, h5: 0x9b05688c, h6: 0x1f83d9ab, h7: 0x5be0cd19,
};

const addSha = (x: ShaState, y: ShaState): ShaState => ({
  h0: x.h0.addWrapping(y.h0), h1: x.h1.addWrapping(y.h1), h2: x.h2.addWrapping(y.h2), h3: x.h3.addWrapping(y.h3),
  h4: x.h4.addWrapping(y.h4), h5: x.h5.addWrapping(y.h5), h6: x.h6.addWrapping(y.h6), h7: x.h7.addWrapping(y.h7),
});

const xorSha = (x: ShaState, y: ShaState): ShaState => ({
  h0: x.h0.xor(y.h0), h1: x.h1.xor(y.h1), h2: x.h2.xor(y.h2), h3: x.h3.xor(y.h3),
  h4: x.h4.xor(y.h4), h5: x.h5.xor(y.h5), h6: x.h6.xor(y.h6), h7: x.h7.xor(y.h7),
});

// SJCL rolling 16-word SHA-256 block compression.
const scheduleWord = (w: List<U32>, c: Int, slot: Int): U32 => {
  const d0 = w.at((c + 1).and(15));
  const e0 = w.at((c + 14).and(15));
  const s0 = d0.rotateRight(7).xor(d0.rotateRight(18)).xor(d0.shiftRight(3));
  const s1 = e0.rotateRight(17).xor(e0.rotateRight(19)).xor(e0.shiftRight(10));
  return w.at(slot).addWrapping(s0).addWrapping(w.at((c + 9).and(15))).addWrapping(s1);
};

const compressLoop = (w: List<U32>, s: ShaState, c: Int): ShaState => {
  const slot = c.and(15);
  const wNextVal = c < 16 ? w.at(slot) : scheduleWord(w, c, slot);
  const ep1 = s.h4.rotateRight(6).xor(s.h4.rotateRight(11)).xor(s.h4.rotateRight(25));
  const ch = s.h6.xor(s.h4.and(s.h5.xor(s.h6)));
  const t1 = wNextVal.addWrapping(s.h7).addWrapping(ep1).addWrapping(ch).addWrapping(kTable.at(c < 64 ? c : 0));
  const ep0 = s.h0.rotateRight(2).xor(s.h0.rotateRight(13)).xor(s.h0.rotateRight(22));
  const maj = s.h0.and(s.h1).xor(s.h2.and(s.h0.xor(s.h1)));
  const nextS: ShaState = {
    h0: t1.addWrapping(ep0).addWrapping(maj),
    h1: s.h0,
    h2: s.h1,
    h3: s.h2,
    h4: s.h3.addWrapping(t1),
    h5: s.h4,
    h6: s.h5,
    h7: s.h6,
  };
  return c < 64
    ? compressLoop(c < 16 ? w : w.set(slot, wNextVal), nextS, c + 1)
    : s;
};

const compress = (s: ShaState, block16: List<U32>): ShaState =>
  addSha(s, compressLoop(block16, s, 0));

const loadBlockFromBytes = (w: List<U32>, data: Bytes, from: Int, i: Int): List<U32> =>
  i < 16
    ? loadBlockFromBytes(w.set(i, data.int32At(from + i * 4).orElse(0).toU32Wrapping()), data, from, i + 1)
    : w;

const processByteBlocks = (data: Bytes, from: Int, s: ShaState): ShaState =>
  from < data.length()
    ? processByteBlocks(data, from + 64, compress(s, loadBlockFromBytes(filled(16, zeroU32), data, from, 0)))
    : s;

const zeroByte: Byte = 0;

const sha256Bytes = (msg: Bytes): ShaState => {
  const len = msg.length();
  const gap = (119 - len % 64) % 64;
  const bits = len * 8;
  const padded = joinBytes(list(
    msg,
    byteOf(128),
    packBytes(filled(gap.natural().orElse(0), zeroByte)),
    word32be(bits.shiftRight(32).toU32Wrapping()),
    word32be(bits.toU32Wrapping()),
  ));
  return processByteBlocks(padded, 0, shaInit);
};

// Pad a 32-bit word array for SHA-256 given total prefix bits (e.g. 512 for HMAC).
const loadWordBlock = (src: List<U32>, from: Int, out: List<U32>, i: Int): List<U32> =>
  i < 16
    ? loadWordBlock(src, from, out.set(i, src.at(from + i)), i + 1)
    : out;

const padZeros = (w: List<U32>, count: Int): List<U32> =>
  count <= 0 ? w : padZeros(w.append(zeroU32), count - 1);

const processWordBlocks = (words: List<U32>, from: Int, s: ShaState): ShaState =>
  from < words.len()
    ? processWordBlocks(words, from + 16, compress(s, loadWordBlock(words, from, filled(16, zeroU32), 0)))
    : s;

const sha256WordsFrom = (initState: ShaState, prefixBits: Int, words: List<U32>): ShaState => {
  const totalBits = prefixBits + words.len() * 32;
  const withMark = words.append(padBitU32);
  const rem = (withMark.len() + 2).and(15);
  const zerosNeeded = rem === 0 ? 0 : 16 - rem;
  const padded = padZeros(withMark, zerosNeeded)
    .append(totalBits.shiftRight(32).toU32Wrapping())
    .append(totalBits.toU32Wrapping());
  return processWordBlocks(padded, 0, initState);
};

// Fast single-block HMAC compression for an 8-word (256-bit) digest from precomputed midstate.
const sha256State8From = (initState: ShaState, s: ShaState): ShaState => {
  const block = list<U32>(
    s.h0, s.h1, s.h2, s.h3, s.h4, s.h5, s.h6, s.h7,
    padBitU32, zeroU32, zeroU32, zeroU32, zeroU32, zeroU32, zeroU32, 768,
  );
  return compress(initState, block);
};

type HmacCtx = { readonly ipad: ShaState; readonly opad: ShaState };

const hashLongKey = (keyBytes: Bytes): List<U32> => {
  const h = sha256Bytes(keyBytes);
  return list<U32>(
    h.h0, h.h1, h.h2, h.h3, h.h4, h.h5, h.h6, h.h7,
    zeroU32, zeroU32, zeroU32, zeroU32, zeroU32, zeroU32, zeroU32, zeroU32,
  );
};

const padShortKey = (keyBytes: Bytes): List<U32> => {
  const padLen = (64 - keyBytes.length()).natural().orElse(0);
  const full = keyBytes.concat(packBytes(filled(padLen, zeroByte)));
  return loadBlockFromBytes(filled(16, zeroU32), full, 0, 0);
};

const keyToBlockWords = (keyBytes: Bytes): List<U32> =>
  keyBytes.length() > 64 ? hashLongKey(keyBytes) : padShortKey(keyBytes);

const xorBlockWords = (w: List<U32>, mask: U32, out: List<U32>, i: Int): List<U32> =>
  i < 16 ? xorBlockWords(w, mask, out.set(i, w.at(i).xor(mask)), i + 1) : out;

const makeHmac = (password: Bytes): HmacCtx => {
  const kw = keyToBlockWords(password);
  const ipadBlock = xorBlockWords(kw, ipadXor, filled(16, zeroU32), 0);
  const opadBlock = xorBlockWords(kw, opadXor, filled(16, zeroU32), 0);
  return {
    ipad: compress(shaInit, ipadBlock),
    opad: compress(shaInit, opadBlock),
  };
};

const hmacWords = (hm: HmacCtx, dataWords: List<U32>): ShaState => {
  const inner = sha256WordsFrom(hm.ipad, 512, dataWords);
  return sha256State8From(hm.opad, inner);
};

const hmacState8 = (hm: HmacCtx, prev: ShaState): ShaState => {
  const inner = sha256State8From(hm.ipad, prev);
  return sha256State8From(hm.opad, inner);
};

const pbkdf2BlockLoop = (hm: HmacCtx, u: ShaState, acc: ShaState, rem: Int): ShaState => {
  const nextU = rem > 0 ? hmacState8(hm, u) : u;
  return rem > 0 ? pbkdf2BlockLoop(hm, nextU, xorSha(acc, nextU), rem - 1) : acc;
};

const stateToWords = (s: ShaState): List<U32> =>
  list<U32>(s.h0, s.h1, s.h2, s.h3, s.h4, s.h5, s.h6, s.h7);

const pbkdf2Blocks = (hm: HmacCtx, salt: List<U32>, count: Int, dkWords: Int, k: Int, out: List<U32>): List<U32> => {
  const u1 = out.len() < dkWords ? hmacWords(hm, salt.append(k.toU32Wrapping())) : shaInit;
  const blk = out.len() < dkWords ? pbkdf2BlockLoop(hm, u1, u1, count - 1) : shaInit;
  return out.len() < dkWords
    ? pbkdf2Blocks(hm, salt, count, dkWords, k + 1, out.concat(stateToWords(blk)))
    : out.take(dkWords);
};

const pbkdf2 = (password: Bytes, saltWords: List<U32>, count: Int, dkWords: Int): List<U32> =>
  pbkdf2Blocks(makeHmac(password), saltWords, count, dkWords, 1, list<U32>());

const wordsToHex = (words: List<U32>): string =>
  joinBytes(words.map(word32be)).hex();

// Official JetStream 3.0 SeaMonster/stanford-crypto-pbkdf2 test vector:
// password = "b4db33f", salt = "BA DB EE FB AD BE EF 00", count = 2048
const passwordBytes = utf8("b4db33f");
const initialSalt = list<U32>(0xbadbeefb, 0xadbeef00);
const expectedFirst = "5436c4c0d73e425a521f4a5a13e0fffe5cd957a823f435385fa0a75068a26803";

const firstDerived = pbkdf2(passwordBytes, initialSalt, 2048, 8);
const firstHex = wordsToHex(firstDerived);

// Chain derived keys as subsequent salts across iterations so every round is data-dependent.
const chainPbkdf2 = (salt: List<U32>, iters: Int): List<U32> =>
  iters <= 0 ? salt : chainPbkdf2(pbkdf2(passwordBytes, salt, 2048, 8), iters - 1);

const finalDerived = chainPbkdf2(firstDerived, 59);
const finalHex = wordsToHex(finalDerived);
const valid = firstHex === expectedFirst;
export const main: Main = print(firstHex, finalHex, valid);
