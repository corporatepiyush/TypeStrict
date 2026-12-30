const held_ = <T>(x: T): T => x;
const even = newtype<Int, "Even">("Even", (n) => n % 2 === 0);
const mkEven = (n: Int): Refined<Int, "Even"> => match(even.parse(n), { some: (s) => s.value, none: () => mkEven(n + 1) });
const keep = (v: List<Refined<Int, "Even">>): List<Refined<Int, "Even">> => v;
const all = Do(function* () {
  const a = keep(list<Refined<Int, "Even">>(mkEven(8)));
  const b = keep(list<Refined<Int, "Even">>(mkEven(-6)));
  const c = keep(list<Refined<Int, "Even">>(mkEven(8)));
  yield* print(show(list<List<Refined<Int, "Even">>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(list<Refined<Int, "Even">>(mkEven(8))));
  yield* print(list<List<Refined<Int, "Even">>>(a, b) === list<List<Refined<Int, "Even">>>(a, c));
  yield* print(some<List<Refined<Int, "Even">>>(a) === some<List<Refined<Int, "Even">>>(b));
  yield* print(some<List<Refined<Int, "Even">>>(c) === none<List<Refined<Int, "Even">>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
