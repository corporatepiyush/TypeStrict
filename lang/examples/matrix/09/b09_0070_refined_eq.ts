const held_ = <T>(x: T): T => x;
const even = newtype<Int, "Even">("Even", (n) => n % 2 === 0);
const mkEven = (n: Int): Refined<Int, "Even"> => match(even.parse(n), { some: (s) => s.value, none: () => mkEven(n + 1) });
const keep = (v: Refined<Int, "Even">): Refined<Int, "Even"> => v;
const all = Do(function* () {
  const a = keep(mkEven(8));
  const b = keep(mkEven(-2));
  const c = keep(mkEven(2));
  yield* print(show(list<Refined<Int, "Even">>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(mkEven(8)));
  yield* print(list<Refined<Int, "Even">>(a, b) === list<Refined<Int, "Even">>(a, c));
  yield* print(some<Refined<Int, "Even">>(a) === some<Refined<Int, "Even">>(b));
  yield* print(some<Refined<Int, "Even">>(c) === none<Refined<Int, "Even">>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
