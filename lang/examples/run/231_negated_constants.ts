// A negated constant is a constant: it takes the kind and size of where it stands.
const a: Int = -(1 + 1);
const b: Int32 = 10 - -(0 - 1);
const c = -(2 * 3);
const d = 3 * -(1 + 1) + -(-4);
const e: Byte = 10 - 1;
const f: number = -(1 + 1);
const g = (x: Int): Int => -(x + 1) * -(true ? 2 : 3);
export const main: Main = print(a, b, c, d, e, f, g(1), -(1 + 2) % 2, -(7 / 2));
