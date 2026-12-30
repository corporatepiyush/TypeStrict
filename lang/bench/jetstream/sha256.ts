// SHA-256 of a chain of digests (as in JetStream's stanford-crypto tests). 32-bit integer
// arithmetic, rotations and array indexing.
type U32 = Integer<"u32">;
const k = list<U32>(
  0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4, 0xab1c5ed5,
  0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe, 0x9bdc06a7, 0xc19bf174,
  0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f, 0x4a7484aa, 0x5cb0a9dc, 0x76f988da,
  0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7, 0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967,
  0x27b70a85, 0x2e1b2138, 0x4d2c6dfc, 0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85,
  0xa2bfe8a1, 0xa81a664b, 0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070,
  0x19a4c116, 0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
  0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7, 0xc67178f2,
);

type State = { a: U32; b: U32; c: U32; d: U32; e: U32; f: U32; g: U32; h: U32 };
const initial: State = {
  a: 0x6a09e667, b: 0xbb67ae85, c: 0x3c6ef372, d: 0xa54ff53a,
  e: 0x510e527f, f: 0x9b05688c, g: 0x1f83d9ab, h: 0x5be0cd19,
};
const zero: Integer<"u32"> = 0;
const at = (xs: List<U32>, i: Int): U32 => xs.get(i).orElse(zero);

const expand = (w: List<U32>, i: Int): List<U32> => {
  const x = w.at((i - 15).max(0));
  const y = w.at((i - 2).max(0));
  const s0 = x.rotateRight(7).xor(x.rotateRight(18)).xor(x.shiftRight(3));
  const s1 = y.rotateRight(17).xor(y.rotateRight(19)).xor(y.shiftRight(10));
  return i < 64
    ? expand(w.set(i, w.at((i - 16).max(0)).addWrapping(s0).addWrapping(w.at((i - 7).max(0))).addWrapping(s1)), i + 1)
    : w;
};

const round = (w: List<U32>, s: State, i: Int): State => {
  const s1 = s.e.rotateRight(6).xor(s.e.rotateRight(11)).xor(s.e.rotateRight(25));
  const ch = s.e.and(s.f).xor(s.e.not().and(s.g));
  const t1 = s.h.addWrapping(s1).addWrapping(ch).addWrapping(at(k, i)).addWrapping(w.at(i));
  const s0 = s.a.rotateRight(2).xor(s.a.rotateRight(13)).xor(s.a.rotateRight(22));
  const maj = s.a.and(s.b).xor(s.a.and(s.c)).xor(s.b.and(s.c));
  return { a: t1.addWrapping(s0).addWrapping(maj), b: s.a, c: s.b, d: s.c, e: s.d.addWrapping(t1), f: s.e, g: s.f, h: s.g };
};
const rounds = (w: List<U32>, s: State, i: Int): State => i < 64 ? rounds(w, round(w, s, i), i + 1) : s;

const add = (x: State, y: State): State => ({
  a: x.a.addWrapping(y.a), b: x.b.addWrapping(y.b), c: x.c.addWrapping(y.c), d: x.d.addWrapping(y.d),
  e: x.e.addWrapping(y.e), f: x.f.addWrapping(y.f), g: x.g.addWrapping(y.g), h: x.h.addWrapping(y.h),
});

const word = (data: Bytes, i: Int): U32 => data.int32At(i).orElse(0).toU32Wrapping();
const load = (w: List<U32>, data: Bytes, from: Int, i: Int): List<U32> =>
  i < 16 ? load(w.set(i, word(data, from + i * 4)), data, from, i + 1) : w;

const blocks = (data: Bytes, from: Int, state: State): State =>
  from < data.length()
    ? blocks(data, from + 64, add(state, rounds(expand(load(filled(64, zero), data, from, 0), 16), state, 0)))
    : state;

const zeros = (n: Int): Bytes => n <= 0 ? noBytes : byteOf(0).concat(zeros(n - 1));
const padded = (message: Bytes): Bytes => {
  const length = message.length();
  const gap = ((119) - length % 64) % 64;
  return joinBytes(list(message, byteOf(128), zeros(gap), int32be(0), (length * 8).toU32().map(word32be).orElse(noBytes)));
};

const sha = (message: Bytes): Bytes => {
  const s = blocks(padded(message), 0, initial);
  return joinBytes(list(s.a, s.b, s.c, s.d, s.e, s.f, s.g, s.h).map(word32be));
};

const chain = (digest: Bytes, n: Int): Bytes => n <= 0 ? digest : chain(sha(digest), n - 1);
export const main: Main = print(sha(utf8("abc")).hex(), chain(utf8("seed"), 100000).hex());
