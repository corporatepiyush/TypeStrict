// A whole number takes the integer size its place asks for, `Int` where nothing asks, and is
// a float where a float is asked. A conversion that can lose nothing is plain, one that could
// gives an `Option`, and keeping only the low bits is asked for by name.
type Count = { seen: Int; small: Byte };
const high: Integer<"u64"> = 0x9e3779b97f4a7c15;
const step: NonZero = 7;
const low = (b: Byte): Int => b.toInt();
const half = (x: number): number => x / 2;
const size = (c: Count): Int => c.seen + c.small.toInt();
const fits = (n: Int): string =>
  `${n.toByte().map((b) => b.show()).orElse("-")} ${n.toI8().map((b) => b.show()).orElse("-")} ${n.toU64().map((b) => b.show()).orElse("-")}`;
const back = (u: Integer<"u64">): string => u.toInt().map((i) => i.show()).orElse("too large");
const byte: Byte = 200;
const signed: Integer<"i8"> = -1;

const run = (): string => join(list(
  list(1, 2, 3).append(-4).sum().show(),
  `${low(255).show()} ${size({ seen: 40, small: 2 }).show()} ${((100) % step).show()} ${high.shiftRight(32).show()}`,
  `${text(half(3))} ${(0.5 + 1).toFixed(2)} ${(4 * 1.5).toFixed(1)}`,
  fits(100), fits(200), fits(300), fits(-1),
  back(high), back(high.shiftRight(1)),
  `${(300).toByteWrapping().show()} ${byte.toI8().map((n) => n.show()).orElse("-")} ${signed.toU32().map((n) => n.show()).orElse("-")} ${signed.toByteWrapping().show()} ${byte.widen().show()} ${byte.toU32().show()} ${signed.toI32().show()} ${high.widen().map((n) => n.show()).orElse("-")}`,
), "\n");
export const main: Main = print(run());
