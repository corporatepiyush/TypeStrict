import { allOf, anyOf, fresh, delayed, same, known, solve, Term, Goal } from "std/logic";
const names = schema<string>();
const t = (s: string): Term<string> => known(names, s);
const parent = (p: Term<string>, c: Term<string>): Goal => anyOf(allOf(same(p, t("a")), same(c, t("b"))), allOf(same(p, t("b")), same(c, t("c"))), allOf(same(p, t("c")), same(c, t("d"))));
const ancestor = (a: Term<string>, d: Term<string>): Goal => anyOf(parent(a, d), fresh<string>((m) => allOf(parent(a, m), delayed(() => ancestor(m, d)))));
const sorted = (r: Result<List<string>, List<string>>): Result<List<string>, List<string>> => r.map((l) => l.unique());
export const main: Main = Do(function* () {
  yield* print(show(sorted(solve(names, 50, 100000, (d) => ancestor(t("a"), d)))));
  yield* print(show(sorted(solve(names, 50, 100000, (a) => ancestor(a, t("d"))))));
  return yield* print(show(sorted(solve(names, 50, 100000, (c) => parent(t("a"), c)))));
});
