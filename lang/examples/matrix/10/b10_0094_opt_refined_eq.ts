const held_ = <T>(x: T): T => x;
const even = newtype<Int, "Even">("Even", (n) => n % 2 === 0);
const mkEven = (n: Int): Refined<Int, "Even"> => match(even.parse(n), { some: (s) => s.value, none: () => mkEven(n + 1) });
const keep = (v: Option<Refined<Int, "Even">>): Option<Refined<Int, "Even">> => v;
const all = Do(function* () {
  const a = keep(none<Refined<Int, "Even">>());
  const b = keep(some<Refined<Int, "Even">>(mkEven(-2)));
  const c = keep(none<Refined<Int, "Even">>());
  yield* print(show(list<Option<Refined<Int, "Even">>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(none<Refined<Int, "Even">>()));
  yield* print(list<Option<Refined<Int, "Even">>>(a, b) === list<Option<Refined<Int, "Even">>>(a, c));
  yield* print(some<Option<Refined<Int, "Even">>>(a) === some<Option<Refined<Int, "Even">>>(b));
  yield* print(some<Option<Refined<Int, "Even">>>(c) === none<Option<Refined<Int, "Even">>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
