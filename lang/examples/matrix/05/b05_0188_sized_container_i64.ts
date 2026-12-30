type R = { a: Int; b: List<Int>; c: Option<Int> };
const id = <T>(x: T): T => x;
const biggest = <T extends Int>(a: T, b: T): T => a < b ? b : a;
export const main: Main = Do(function* () {
const r: R = { a: 9223372036854775807, b: list<Int>(9223372036854775807, -9223372036854775808, 0, 1, 9223372036854775807), c: some(-9223372036854775808) };
  yield* print(show(r));
  yield* print(show(r.b.sorted()));
  yield* print(show(r.b.unique()));
  yield* print(id(r.a));
  yield* print(biggest(r.a, r.b.get(1).orElse(0)));
  yield* print(r === r);
  yield* print(show(r.b.fold(dict<Int, Int>(), (d, k) => d.set(k, d.get(k).orElse(0) + 1))));
  return yield* print(show(r.b.groupBy((v) => v).keys()));
});
