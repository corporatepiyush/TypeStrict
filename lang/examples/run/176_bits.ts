const a: Integer<"u32"> = 0xd76aa478;
const b: Integer<"u32"> = 4294967295;
export const main: Main = print(
  a.show(), a.addWrapping(b).show(), a.rotateLeft(7).show(), a.shiftRight(8).show(), a.xor(b).show(), a.not().show(),
  a.toByteWrapping().show(), a.toI32Wrapping().show(), a.widen().show(), (-1).toU32Wrapping().show(), (5).and(3).show(), (1).shiftLeft(40).show(),
  (9007199254740991).mulWrapping(1000003).show());
