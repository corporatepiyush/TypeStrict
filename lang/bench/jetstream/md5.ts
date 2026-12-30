// MD5 of a long message, repeatedly (SunSpider's crypto-md5): 32-bit arithmetic.
type U32 = Integer<"u32">;
const k = list<U32>(
  0xd76aa478, 0xe8c7b756, 0x242070db, 0xc1bdceee, 0xf57c0faf, 0x4787c62a, 0xa8304613, 0xfd469501,
  0x698098d8, 0x8b44f7af, 0xffff5bb1, 0x895cd7be, 0x6b901122, 0xfd987193, 0xa679438e, 0x49b40821,
  0xf61e2562, 0xc040b340, 0x265e5a51, 0xe9b6c7aa, 0xd62f105d, 0x02441453, 0xd8a1e681, 0xe7d3fbc8,
  0x21e1cde6, 0xc33707d6, 0xf4d50d87, 0x455a14ed, 0xa9e3e905, 0xfcefa3f8, 0x676f02d9, 0x8d2a4c8a,
  0xfffa3942, 0x8771f681, 0x6d9d6122, 0xfde5380c, 0xa4beea44, 0x4bdecfa9, 0xf6bb4b60, 0xbebfbc70,
  0x289b7ec6, 0xeaa127fa, 0xd4ef3085, 0x04881d05, 0xd9d4d039, 0xe6db99e5, 0x1fa27cf8, 0xc4ac5665,
  0xf4292244, 0x432aff97, 0xab9423a7, 0xfc93a039, 0x655b59c3, 0x8f0ccc92, 0xffeff47d, 0x85845dd1,
  0x6fa87e4f, 0xfe2ce6e0, 0xa3014314, 0x4e0811a1, 0xf7537e82, 0xbd3af235, 0x2ad7d2bb, 0xeb86d391,
);
const shifts = list(7, 12, 17, 22, 5, 9, 14, 20, 4, 11, 16, 23, 6, 10, 15, 21);
type State = { a: U32; b: U32; c: U32; d: U32 };
const zero: Integer<"u32"> = 0;
const le = (data: Bytes, at: Int): U32 =>
  data.at(at).orElse(0).toU32Wrapping()
    .or(data.at(at + 1).orElse(0).toU32Wrapping().shiftLeft(8))
    .or(data.at(at + 2).orElse(0).toU32Wrapping().shiftLeft(16))
    .or(data.at(at + 3).orElse(0).toU32Wrapping().shiftLeft(24));

const steps = (data: Bytes, from: Int, s: State, i: Int): State => {
  const quarter = i.shiftRight(4);
  const f = quarter === 0 ? s.b.and(s.c).or(s.b.not().and(s.d))
    : quarter === 1 ? s.d.and(s.b).or(s.d.not().and(s.c))
    : quarter === 2 ? s.b.xor(s.c).xor(s.d)
    : s.c.xor(s.b.or(s.d.not()));
  const g = quarter === 0 ? i
    : quarter === 1 ? (i * 5 + 1).and(15)
    : quarter === 2 ? (i * 3 + 5).and(15)
    : (i * 7).and(15);
  const sum = s.a.addWrapping(f).addWrapping(k.get(i).orElse(zero)).addWrapping(le(data, from + g * 4));
  const rotation = shifts.get(quarter * 4 + i.and(3)).orElse(0);
  return i < 64
    ? steps(data, from, { a: s.d, b: s.b.addWrapping(sum.rotateLeft(rotation)), c: s.b, d: s.c }, i + 1)
    : s;
};
const blocks = (data: Bytes, from: Int, s: State): State => {
  return from < data.length()
    ? blocks(data, from + 64, sum(s, steps(data, from, s, 0)))
    : s;
};
const sum = (x: State, y: State): State => ({ a: x.a.addWrapping(y.a), b: x.b.addWrapping(y.b), c: x.c.addWrapping(y.c), d: x.d.addWrapping(y.d) });
const little = (v: U32): Bytes => joinBytes(list(0, 8, 16, 24).map((n) => byteOf(v.shiftRight(n).toByteWrapping())));
const zeros = (n: Int): Bytes => n <= 0 ? noBytes : byteOf(0).concat(zeros(n - 1));
const digest = (message: Bytes): Bytes => {
  const length = message.length();
  const gap = ((119) - length % 64) % 64;
  const bits = (length * 8).toU64Wrapping();
  const padded = joinBytes(list(message, byteOf(128), zeros(gap), little(bits.toU32Wrapping()), little(bits.shiftRight(32).toU32Wrapping())));
  const s = blocks(padded, 0, { a: 0x67452301, b: 0xefcdab89, c: 0x98badcfe, d: 0x10325476 });
  return joinBytes(list(little(s.a), little(s.b), little(s.c), little(s.d)));
};
const chain = (d: Bytes, n: Int): Bytes => n <= 0 ? d : chain(digest(d.concat(d).concat(d).concat(d)), n - 1);
export const main: Main = print(digest(utf8("abc")).hex(), chain(utf8("seed"), 50000).hex());
