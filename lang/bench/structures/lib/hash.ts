// A 64-bit mixer (the finaliser of SplitMix64): the sketches' hash functions.
type U64 = Integer<"u64">;
const a: U64 = 0x9e3779b97f4a7c15;
const b: U64 = 0xbf58476d1ce4e5b9;
const c: U64 = 0x94d049bb133111eb;
export const hash = (value: Int, seed: Int): U64 => {
  const z0 = value.toU64Wrapping().addWrapping(seed.toU64Wrapping().addWrapping(1).mulWrapping(a));
  const z1 = z0.xor(z0.shiftRight(30)).mulWrapping(b);
  const z2 = z1.xor(z1.shiftRight(27)).mulWrapping(c);
  return z2.xor(z2.shiftRight(31));
};
