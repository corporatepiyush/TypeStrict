// Numbers written among text go into one buffer: every size and sign, long and short.
const line = (a: Int, b: Byte, c: Integer<"u64">, d: Int32): string => `a=${a} b=${b} c=${c.show()} d=${d}.`;
const long = (n: Int): string => `${n}-${n}-${n}-${n}-${n}-${n}-${n}-${n}-${n}-${n}-${n}-${n}-${n}-${n}-${n}-${n}-${n}-${n}-${n}-${n}-${n}-${n}`;
const grown = (n: Int, acc: string): string => n === 0 ? acc : grown(n - 1, acc + `${n},`);
export const main: Main = `${line(-9223372036854775807, 255, 18446744073709551615, -5)} ${long(1234567)} ${grown(5, "")}`;
