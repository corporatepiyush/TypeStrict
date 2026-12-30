// Extended crypto benchmark: FIPS 180-4 SHA-512 in pure TypeStrict (64-bit U64).
type U64 = Integer<"u64">;

const zeroU64: U64 = 0;
const zeroByte: Byte = 0;

const kTable: List<U64> = list<U64>(
  0x428a2f98d728ae22, 0x7137449123ef65cd, 0xb5c0fbcfec4d3b2f, 0xe9b5dba58189dbbc,
  0x3956c25bf348b538, 0x59f111f1b605d019, 0x923f82a4af194f9b, 0xab1c5ed5da6d8118,
  0xd807aa98a3030242, 0x12835b0145706fbe, 0x243185be4ee4b28c, 0x550c7dc3d5ffb4e2,
  0x72be5d74f27b896f, 0x80deb1fe3b1696b1, 0x9bdc06a725c71235, 0xc19bf174cf692694,
  0xe49b69c19ef14ad2, 0xefbe4786384f25e3, 0x0fc19dc68b8cd5b5, 0x240ca1cc77ac9c65,
  0x2de92c6f592b0275, 0x4a7484aa6ea6e483, 0x5cb0a9dcbd41fbd4, 0x76f988da831153b5,
  0x983e5152ee66dfab, 0xa831c66d2db43210, 0xb00327c898fb213f, 0xbf597fc7beef0ee4,
  0xc6e00bf33da88fc2, 0xd5a79147930aa725, 0x06ca6351e003826f, 0x142929670a0e6e70,
  0x27b70a8546d22ffc, 0x2e1b21385c26c926, 0x4d2c6dfc5ac42aed, 0x53380d139d95b3df,
  0x650a73548baf63de, 0x766a0abb3c77b2a8, 0x81c2c92e47edaee6, 0x92722c851482353b,
  0xa2bfe8a14cf10364, 0xa81a664bbc423001, 0xc24b8b70d0f89791, 0xc76c51a30654be30,
  0xd192e819d6ef5218, 0xd69906245565a910, 0xf40e35855771202a, 0x106aa07032bbd1b8,
  0x19a4c116b8d2d0c8, 0x1e376c085141ab53, 0x2748774cdf8eeb99, 0x34b0bcb5e19b48a8,
  0x391c0cb3c5c95a63, 0x4ed8aa4ae3418acb, 0x5b9cca4f7763e373, 0x682e6ff3d6b2b8a3,
  0x748f82ee5defb2fc, 0x78a5636f43172f60, 0x84c87814a1f0ab72, 0x8cc702081a6439ec,
  0x90befffa23631e28, 0xa4506cebde82bde9, 0xbef9a3f7b2c67915, 0xc67178f2e372532b,
  0xca273eceea26619c, 0xd186b8c721c0c207, 0xeada7dd6cde0eb1e, 0xf57d4f7fee6ed178,
  0x06f067aa72176fba, 0x0a637dc5a2c898a6, 0x113f9804bef90dae, 0x1b710b35131c471b,
  0x28db77f523047d84, 0x32caab7b40c72493, 0x3c9ebe0a15c9bebc, 0x431d67c49c100d4c,
  0x4cc5d4becb3e42b6, 0x597f299cfc657e2a, 0x5fcb6fab3ad6faec, 0x6c44198c4a475817,
);

type Sha512State = {
  readonly h0: U64; readonly h1: U64; readonly h2: U64; readonly h3: U64;
  readonly h4: U64; readonly h5: U64; readonly h6: U64; readonly h7: U64;
};

const initState: Sha512State = {
  h0: 0x6a09e667f3bcc908, h1: 0xbb67ae8584caa73b,
  h2: 0x3c6ef372fe94f82b, h3: 0xa54ff53a5f1d36f1,
  h4: 0x510e527fade682d1, h5: 0x9b05688c2b3e6c1f,
  h6: 0x1f83d9abfb41bd6b, h7: 0x5be0cd19137e2179,
};

const zeroBlock16: List<U64> = filled(16, zeroU64);

const addState = (x: Sha512State, y: Sha512State): Sha512State => ({
  h0: x.h0.addWrapping(y.h0), h1: x.h1.addWrapping(y.h1),
  h2: x.h2.addWrapping(y.h2), h3: x.h3.addWrapping(y.h3),
  h4: x.h4.addWrapping(y.h4), h5: x.h5.addWrapping(y.h5),
  h6: x.h6.addWrapping(y.h6), h7: x.h7.addWrapping(y.h7),
});

const loadU64BE = (data: Bytes, off: Int): U64 => {
  const hi = data.int32At(off).orElse(0).toU32Wrapping().toU64();
  const lo = data.int32At(off + 4).orElse(0).toU32Wrapping().toU64();
  return hi.shiftLeft(32).or(lo);
};

const word64be = (w: U64): Bytes =>
  word32be(w.shiftRight(32).toU32Wrapping()).concat(word32be(w.toU32Wrapping()));

const loadBlock16 = (data: Bytes, from: Int, w: List<U64>, i: Int): List<U64> =>
  i < 16 ? loadBlock16(data, from, w.set(i, loadU64BE(data, from + i * 8)), i + 1) : w;

const scheduleWord = (w: List<U64>, c: Int, slot: Int): U64 => {
  const w15 = w.at((c + 1).and(15));
  const w2 = w.at((c + 14).and(15));
  const s0 = w15.rotateRight(1).xor(w15.rotateRight(8)).xor(w15.shiftRight(7));
  const s1 = w2.rotateRight(19).xor(w2.rotateRight(61)).xor(w2.shiftRight(6));
  return w.at(slot).addWrapping(s0).addWrapping(w.at((c + 9).and(15))).addWrapping(s1);
};

const compressLoop = (w: List<U64>, s: Sha512State, c: Int): Sha512State => {
  const slot = c.and(15);
  const wVal = c < 16 ? w.at(slot) : scheduleWord(w, c, slot);
  const sig1 = s.h4.rotateRight(14).xor(s.h4.rotateRight(18)).xor(s.h4.rotateRight(41));
  const ch = s.h4.and(s.h5).xor(s.h4.not().and(s.h6));
  const t1 = s.h7.addWrapping(sig1).addWrapping(ch).addWrapping(kTable.at(c < 80 ? c : 0)).addWrapping(wVal);
  const sig0 = s.h0.rotateRight(28).xor(s.h0.rotateRight(34)).xor(s.h0.rotateRight(39));
  const maj = s.h0.and(s.h1).xor(s.h0.and(s.h2)).xor(s.h1.and(s.h2));
  const nextS: Sha512State = {
    h0: t1.addWrapping(sig0).addWrapping(maj),
    h1: s.h0,
    h2: s.h1,
    h3: s.h2,
    h4: s.h3.addWrapping(t1),
    h5: s.h4,
    h6: s.h5,
    h7: s.h6,
  };
  return c < 80
    ? compressLoop(c < 16 ? w : w.set(slot, wVal), nextS, c + 1)
    : s;
};

const processBlocks = (data: Bytes, from: Int, len: Int, s: Sha512State): Sha512State =>
  from < len
    ? processBlocks(
        data,
        from + 128,
        len,
        addState(s, compressLoop(loadBlock16(data, from, zeroBlock16, 0), s, 0)),
      )
    : s;

const padMessage = (msg: Bytes): Bytes => {
  const len = msg.length();
  const gap = (239 - len % 128) % 128;
  const bits = len.toU64Wrapping().mulWrapping(8);
  return joinBytes(list(
    msg,
    byteOf(128),
    packBytes(filled(gap.natural().orElse(0), zeroByte)),
    word64be(zeroU64),
    word64be(bits),
  ));
};

const stateToBytes = (s: Sha512State): Bytes =>
  joinBytes(list(
    word64be(s.h0), word64be(s.h1), word64be(s.h2), word64be(s.h3),
    word64be(s.h4), word64be(s.h5), word64be(s.h6), word64be(s.h7),
  ));

const sha512Bytes = (msg: Bytes): Bytes => {
  const padded = padMessage(msg);
  return stateToBytes(processBlocks(padded, 0, padded.length(), initState));
};

const chainHashes = (state: Bytes, rem: Int): Bytes =>
  rem <= 0 ? state : chainHashes(sha512Bytes(state), rem - 1);

const expectedAbc =
  "ddaf35a193617abacc417349ae20413112e6fa4e89a97ea20a9eeee64b55d39a" +
  "2192992a274fc1a836ba3c23a3feebbd454d4423643ce80e2a9ac94fa54ca49f";

const expectedTwoBlock =
  "8e959b75dae313da8cf4f72814fc143f8f7779c6eb9f7fa17299aeadb6889018" +
  "501d289e4900f7e4331b99dec4b5433ac7d329eeb6dd26545e96e55b874be909";

const twoBlockInput =
  "abcdefghbcdefghicdefghijdefghijkefghijklfghijklmghijklmnhijklmno" +
  "ijklmnopjklmnopqklmnopqrlmnopqrsmnopqrstnopqrstu";

const abcBytes = sha512Bytes(utf8("abc"));
const abcHex = abcBytes.hex();
const twoBlockHex = sha512Bytes(utf8(twoBlockInput)).hex();
const chainedHex = chainHashes(abcBytes, 25000).hex();
const valid = abcHex === expectedAbc && twoBlockHex === expectedTwoBlock;

export const main: Main = print(abcHex, twoBlockHex, chainedHex, valid);
