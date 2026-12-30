const even = newtype<Int, "Even">("Even", (n) => n % 2 === 0);
const mkEven = (n: Int): Refined<Int, "Even"> => match(even.parse(n), { some: (s) => s.value, none: () => mkEven(n + 1) });
const keep = (v: Refined<Int, "Even">): Refined<Int, "Even"> => v;
const all = Do(function* () {
  const a = keep(mkEven(-6));
  const b = keep(mkEven(-2));
  const c = keep(mkEven(-6));
  const dv = dict<Int, Refined<Int, "Even">>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Refined<Int, "Even">>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<Refined<Int, "Even">>(), (acc, _n, v) => acc.concat(list<Refined<Int, "Even">>(v)))));
  return yield* print(dv === dict<Int, Refined<Int, "Even">>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
