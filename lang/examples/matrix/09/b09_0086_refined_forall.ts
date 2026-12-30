const even = newtype<Int, "Even">("Even", (n) => n % 2 === 0);
const mkEven = (n: Int): Refined<Int, "Even"> => match(even.parse(n), { some: (s) => s.value, none: () => mkEven(n + 1) });
const keep = (v: Refined<Int, "Even">): Refined<Int, "Even"> => v;
const all = Do(function* () {
  const a = keep(mkEven(8));
  const b = keep(mkEven(-4));
  const c = keep(mkEven(0));
  yield* print(show(list<Refined<Int, "Even">>(a, b, c)));
  yield* print(show(counterexample((v: Refined<Int, "Even">) => v === v)));
  yield* print(show(counterexample((v: Refined<Int, "Even">) => list<Refined<Int, "Even">>(v).len() === 1)));
  yield* print(counterexample((v: Refined<Int, "Even">) => show(v) === show(v)) === none());
  return yield* print(show(a));
});
export const main: Main = all;
