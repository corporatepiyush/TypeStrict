import { allOf, anyOf, fresh, known, same, solve } from "std/logic";
const even = newtype<Int, "Even">("Even", (n) => n % 2 === 0);
const mkEven = (n: Int): Refined<Int, "Even"> => match(even.parse(n), { some: (s) => s.value, none: () => mkEven(n + 1) });
const keep = (v: Refined<Int, "Even">): Refined<Int, "Even"> => v;
const sc = schema<Refined<Int, "Even">>();
const all = Do(function* () {
  const a = keep(mkEven(0));
  const b = keep(mkEven(8));
  const c = keep(mkEven(8));
  yield* print(show(list<Refined<Int, "Even">>(a, b, c)));
  yield* print(show(solve(sc, 3, 100, (q) => same(q, known(sc, a)))));
  yield* print(show(solve(sc, 3, 100, (q) => anyOf(same(q, known(sc, a)), same(q, known(sc, b))))));
  yield* print(show(solve(sc, 3, 100, (q) => allOf(same(q, known(sc, a)), same(q, known(sc, c))))));
  return yield* print(show(solve(sc, 3, 100, (q) => fresh<Refined<Int, "Even">>((m) => allOf(same(m, known(sc, b)), same(q, m))))));
});
export const main: Main = all;
