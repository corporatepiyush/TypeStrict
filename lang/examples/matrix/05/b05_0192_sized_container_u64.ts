type R = { a: Integer<"u64">; b: List<Integer<"u64">>; c: Option<Integer<"u64">> };
const id = <T>(x: T): T => x;
const biggest = <T extends Integer<"u64">>(a: T, b: T): T => a < b ? b : a;
export const main: Main = Do(function* () {
const r: R = { a: 18446744073709551615, b: list<Integer<"u64">>(18446744073709551615, 0, 0, 1, 18446744073709551615), c: some(0) };
  yield* print(show(r));
  yield* print(show(r.b.sorted()));
  yield* print(show(r.b.unique()));
  yield* print(id(r.a));
  yield* print(biggest(r.a, r.b.get(1).orElse(0)));
  yield* print(r === r);
  yield* print(show(r.b.fold(dict<Integer<"u64">, Int>(), (d, k) => d.set(k, d.get(k).orElse(0) + 1))));
  return yield* print(show(r.b.groupBy((v) => v).keys()));
});
