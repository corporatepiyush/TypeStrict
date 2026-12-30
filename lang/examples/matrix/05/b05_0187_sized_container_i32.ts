type R = { a: Int32; b: List<Int32>; c: Option<Int32> };
const id = <T>(x: T): T => x;
const biggest = <T extends Int32>(a: T, b: T): T => a < b ? b : a;
export const main: Main = Do(function* () {
const r: R = { a: 2147483647, b: list<Int32>(2147483647, -2147483648, 0, 1, 2147483647), c: some(-2147483648) };
  yield* print(show(r));
  yield* print(show(r.b.sorted()));
  yield* print(show(r.b.unique()));
  yield* print(id(r.a));
  yield* print(biggest(r.a, r.b.get(1).orElse(0)));
  yield* print(r === r);
  yield* print(show(r.b.fold(dict<Int32, Int>(), (d, k) => d.set(k, d.get(k).orElse(0) + 1))));
  return yield* print(show(r.b.groupBy((v) => v).keys()));
});
