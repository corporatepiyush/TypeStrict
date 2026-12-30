type T = [Int, string, boolean, number];
const swap = (t: T): [number, boolean, string, Int] => { const [a, b, c, d] = t; return [d, c, b, a]; };
const third = (t: T): boolean => { const [, , c] = t; return c; };
export const main: Main = Do(function* () {
const t: T = [30, "Q\"q", true, -0.75];
  yield* print(show(t));
  yield* print(t[0]);
  yield* print(t[1]);
  yield* print(show(swap(t)));
  yield* print(third(t));
  yield* print(t === t);
  yield* print(t[0] + t[0]);
  return yield* print(show(field(t, (v) => v[0]).set(1000)));
});
