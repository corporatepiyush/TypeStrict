import { allOf, anyOf, fresh, known, same, solve } from "std/logic";
const keep = (v: Option<boolean>): Option<boolean> => v;
const sc = schema<Option<boolean>>();
const all = Do(function* () {
  const a = keep(some<boolean>(false));
  const b = keep(some<boolean>(true));
  const c = keep(some<boolean>(false));
  yield* print(show(list<Option<boolean>>(a, b, c)));
  yield* print(show(solve(sc, 3, 100, (q) => same(q, known(sc, a)))));
  yield* print(show(solve(sc, 3, 100, (q) => anyOf(same(q, known(sc, a)), same(q, known(sc, b))))));
  yield* print(show(solve(sc, 3, 100, (q) => allOf(same(q, known(sc, a)), same(q, known(sc, c))))));
  return yield* print(show(solve(sc, 3, 100, (q) => fresh<Option<boolean>>((m) => allOf(same(m, known(sc, b)), same(q, m))))));
});
export const main: Main = all;
