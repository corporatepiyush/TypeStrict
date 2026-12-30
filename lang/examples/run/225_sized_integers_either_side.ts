// A literal takes the size of what stands beside it, on either side; every size has abs, min and max.
const one: Byte = 1;
const three: Byte = 3 - one;
const f = (a: Byte): Byte => 10 - a;
const g = (a: Int32): Int32 => -a + 3 * a;
const h = (a: Integer<"i8">): string => (-a).show();
const w = (a: Integer<"u64">): boolean => 100 > a && 5 === a - 2;
const deep = (a: Byte, b: Byte): Byte => 200 - (a * b) + (a === b ? 1 : a);
const size = (a: Int32): string => a.abs().max(3).min(a.max(9)).show();
export const main: Main = print(three, f(3), g(5), h(7), w(7), deep(3, 4), size(-7), size(2));
