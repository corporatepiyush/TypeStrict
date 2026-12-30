// `min`, `max` and `abs` keep the size of the integer they are asked of.
const bounds = (a: Byte, b: Byte): string => `${a.min(b).show()},${a.max(b).show()}`;
const wide = (a: Int32, b: Int32): string => `${a.min(b).show()},${a.max(b).show()},${a.abs().show()}`;

export const main: Main = print(bounds(200, 7), wide(-5, 3));
