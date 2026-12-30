type R = { a: Integer<"i16">; b: List<Integer<"i16">>; c: Option<Integer<"i16">> };
const id = <T>(x: T): T => x;
const biggest = <T extends Integer<"i16">>(a: T, b: T): T => a < b ? b : a;
export const main: Main = Do(function* () {
const r: R = { a: 32767, b: list<Integer<"i16">>(32767, -32768, 0, 1, 32767), c: some(-32768) };
  yield* print(show(r));
  yield* print(show(r.b.sorted()));
  yield* print(show(r.b.unique()));
  yield* print(id(r.a));
  yield* print(biggest(r.a, r.b.get(1).orElse(0)));
  yield* print(r === r);
  yield* print(show(r.b.fold(dict<Integer<"i16">, Int>(), (d, k) => d.set(k, d.get(k).orElse(0) + 1))));
  return yield* print(show(r.b.groupBy((v) => v).keys()));
});
