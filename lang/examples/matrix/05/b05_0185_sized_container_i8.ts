type R = { a: Integer<"i8">; b: List<Integer<"i8">>; c: Option<Integer<"i8">> };
const id = <T>(x: T): T => x;
const biggest = <T extends Integer<"i8">>(a: T, b: T): T => a < b ? b : a;
export const main: Main = Do(function* () {
const r: R = { a: 127, b: list<Integer<"i8">>(127, -128, 0, 1, 127), c: some(-128) };
  yield* print(show(r));
  yield* print(show(r.b.sorted()));
  yield* print(show(r.b.unique()));
  yield* print(id(r.a));
  yield* print(biggest(r.a, r.b.get(1).orElse(0)));
  yield* print(r === r);
  yield* print(show(r.b.fold(dict<Integer<"i8">, Int>(), (d, k) => d.set(k, d.get(k).orElse(0) + 1))));
  return yield* print(show(r.b.groupBy((v) => v).keys()));
});
