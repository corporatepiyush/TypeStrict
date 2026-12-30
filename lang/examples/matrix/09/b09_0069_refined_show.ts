const even = newtype<Int, "Even">("Even", (n) => n % 2 === 0);
const mkEven = (n: Int): Refined<Int, "Even"> => match(even.parse(n), { some: (s) => s.value, none: () => mkEven(n + 1) });
const keep = (v: Refined<Int, "Even">): Refined<Int, "Even"> => v;
const all = Do(function* () {
  const a = keep(mkEven(4));
  const b = keep(mkEven(-8));
  const c = keep(mkEven(-2));
  yield* print(show(list<Refined<Int, "Even">>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Refined<Int, "Even">>(a, b, c)));
  yield* print(show(some<Refined<Int, "Even">>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
