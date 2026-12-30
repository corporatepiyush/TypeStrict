const i16 = (n: Int): Bytes => n.toI16().map(int16be).orElse(noBytes);
const u16 = (n: Int): Bytes => n.toU16().map(word16be).orElse(noBytes);
const i32 = (n: Int): Bytes => n.toI32().map(int32be).orElse(noBytes);
const u32 = (n: Int): Bytes => n.toU32().map(word32be).orElse(noBytes);
const one = (n: Int): Bytes => n.toByte().map(byteOf).orElse(noBytes);
export const main: Main = Do(function* () {
  yield* print(i16(127).hex());
  yield* print(i32(127).hex());
  yield* print(u16(127).hex());
  yield* print(u32(127).hex());
  yield* print(one(127).hex());
  yield* print(show(i16(127).int16At(0)));
  yield* print(show(i32(127).int32At(0)));
  yield* print(show(i16(127).int16At(1)));
  yield* print(show(i32(127).int32At(-1)));
  return yield* print(show(joinBytes(list(i16(127), i32(127))).int32At(2)));
});
