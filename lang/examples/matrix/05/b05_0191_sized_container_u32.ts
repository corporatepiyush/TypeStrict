type R = { a: Integer<"u32">; b: List<Integer<"u32">>; c: Option<Integer<"u32">> };
const id = <T>(x: T): T => x;
const biggest = <T extends Integer<"u32">>(a: T, b: T): T => a < b ? b : a;
export const main: Main = Do(function* () {
const r: R = { a: 4294967295, b: list<Integer<"u32">>(4294967295, 0, 0, 1, 4294967295), c: some(0) };
  yield* print(show(r));
  yield* print(show(r.b.sorted()));
  yield* print(show(r.b.unique()));
  yield* print(id(r.a));
  yield* print(biggest(r.a, r.b.get(1).orElse(0)));
  yield* print(r === r);
  yield* print(show(r.b.fold(dict<Integer<"u32">, Int>(), (d, k) => d.set(k, d.get(k).orElse(0) + 1))));
  return yield* print(show(r.b.groupBy((v) => v).keys()));
});
