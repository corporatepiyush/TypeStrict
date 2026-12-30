type Matrix = { a: Int; b: Int; c: Int; d: Int };
const times = (x: Matrix, y: Matrix): Matrix => ({
  a: x.a * y.a + x.b * y.c, b: x.a * y.b + x.b * y.d,
  c: x.c * y.a + x.d * y.c, d: x.c * y.b + x.d * y.d,
});
const identity: Matrix = { a: 1, b: 0, c: 0, d: 1 };
const fibMatrix: Matrix = { a: 1, b: 1, c: 1, d: 0 };
const power = range(0, 60).fold(identity, (acc, i) => times(acc, fibMatrix));
export const main: Main = print(power.b.show());
