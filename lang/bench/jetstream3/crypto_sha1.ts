// JetStream 3.0: SunSpider crypto-sha1 (FIPS PUB 180-1 SHA-1).
type U32 = Integer<"u32">;

type State = { readonly a: U32; readonly b: U32; readonly c: U32; readonly d: U32; readonly e: U32 };

const initial: State = {
  a: 0x67452301,
  b: 0xefcdab89,
  c: 0x98badcfe,
  d: 0x10325476,
  e: 0xc3d2e1f0,
};

const zeroU32: U32 = 0;
const k0: U32 = 0x5a827999;
const k1: U32 = 0x6ed9eba1;
const k2: U32 = 0x8f1bbcdc;
const k3: U32 = 0xca62c1d6;

const ft = (t: Int, b: U32, c: U32, d: U32): U32 =>
  t < 20 ? b.and(c).or(b.not().and(d))
  : t < 40 ? b.xor(c).xor(d)
  : t < 60 ? b.and(c).or(b.and(d)).or(c.and(d))
  : b.xor(c).xor(d);

const kt = (t: Int): U32 =>
  t < 20 ? k0
  : t < 40 ? k1
  : t < 60 ? k2
  : k3;

const wordAt = (data: Bytes, offset: Int): U32 => data.int32At(offset).orElse(0).toU32Wrapping();

const loadBlock = (w: List<U32>, data: Bytes, from: Int, j: Int): List<U32> =>
  j < 16 ? loadBlock(w.set(j, wordAt(data, from + j * 4)), data, from, j + 1) : w;

const expand = (w: List<U32>, j: Int): List<U32> => {
  const x = w.at((j - 3).max(0))
    .xor(w.at((j - 8).max(0)))
    .xor(w.at((j - 14).max(0)))
    .xor(w.at((j - 16).max(0)))
    .rotateLeft(1);
  return j < 80 ? expand(w.set(j, x), j + 1) : w;
};

const rounds = (w: List<U32>, s: State, j: Int): State => {
  const t = s.a.rotateLeft(5)
    .addWrapping(ft(j, s.b, s.c, s.d))
    .addWrapping(s.e)
    .addWrapping(w.at(j))
    .addWrapping(kt(j));
  return j < 80
    ? rounds(w, { a: t, b: s.a, c: s.b.rotateLeft(30), d: s.c, e: s.d }, j + 1)
    : s;
};

const addState = (x: State, y: State): State => ({
  a: x.a.addWrapping(y.a),
  b: x.b.addWrapping(y.b),
  c: x.c.addWrapping(y.c),
  d: x.d.addWrapping(y.d),
  e: x.e.addWrapping(y.e),
});

const processBlocks = (data: Bytes, from: Int, s: State): State =>
  from < data.length()
    ? processBlocks(
        data,
        from + 64,
        addState(s, rounds(expand(loadBlock(filled(80, zeroU32), data, from, 0), 16), s, 0)),
      )
    : s;

const zeroByte: Byte = 0;

const padMessage = (msg: Bytes): Bytes => {
  const len = msg.length();
  const gap = (119 - len % 64) % 64;
  const bits = len * 8;
  const hi = bits.shiftRight(32).toU32Wrapping();
  const lo = bits.toU32Wrapping();
  return joinBytes(list(
    msg,
    byteOf(128),
    packBytes(filled(gap.natural().orElse(0), zeroByte)),
    word32be(hi),
    word32be(lo),
  ));
};

const sha1Hex = (msg: Bytes): string => {
  const s = processBlocks(padMessage(msg), 0, initial);
  return joinBytes(list(word32be(s.a), word32be(s.b), word32be(s.c), word32be(s.d), word32be(s.e))).hex();
};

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

const doubleBytes = (b: Bytes, times: Int): Bytes =>
  times <= 0 ? b : doubleBytes(b.concat(b), times - 1);

const plainBytes = doubleBytes(utf8(baseText), 4);
const expectedAbc = "a9993e364706816aba3e25717850c26c9cd0d89d";
const expectedPlain = "2524d264def74cce2498bf112bedf00e6c0b796d";

type RunAcc = { readonly last: string; readonly matched: Int };

const stepBench = (acc: RunAcc): RunAcc => {
  const digest = sha1Hex(plainBytes);
  return { last: digest, matched: digest === expectedPlain ? acc.matched + 1 : acc.matched };
};

const bench = (iters: Int, acc: RunAcc): RunAcc =>
  iters <= 0 ? acc : bench(iters - 1, stepBench(acc));

const abcDigest = sha1Hex(utf8("abc"));
const res = bench(1500, { last: "", matched: 0 });
const valid = abcDigest === expectedAbc && res.matched === 1500;
export const main: Main = print(abcDigest, res.last, res.matched, valid);
