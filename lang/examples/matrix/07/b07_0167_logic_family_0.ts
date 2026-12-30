import { allOf, anyOf, fresh, delayed, same, known, solve, Term, Goal } from "std/logic";
const names = schema<string>();
const t = (s: string): Term<string> => known(names, s);
const parent = (p: Term<string>, c: Term<string>): Goal => anyOf(allOf(same(p, t("tom")), same(c, t("bob"))), allOf(same(p, t("tom")), same(c, t("liz"))), allOf(same(p, t("bob")), same(c, t("ann"))), allOf(same(p, t("bob")), same(c, t("pat"))), allOf(same(p, t("pat")), same(c, t("jim"))));
const ancestor = (a: Term<string>, d: Term<string>): Goal => anyOf(parent(a, d), fresh<string>((m) => allOf(parent(a, m), delayed(() => ancestor(m, d)))));
const sorted = (r: Result<List<string>, List<string>>): Result<List<string>, List<string>> => r.map((l) => l.unique());
export const main: Main = Do(function* () {
  yield* print(show(sorted(solve(names, 50, 100000, (d) => ancestor(t("tom"), d)))));
  yield* print(show(sorted(solve(names, 50, 100000, (a) => ancestor(a, t("jim"))))));
  return yield* print(show(sorted(solve(names, 50, 100000, (c) => parent(t("tom"), c)))));
});
