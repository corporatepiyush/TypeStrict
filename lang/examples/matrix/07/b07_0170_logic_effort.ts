import { anyOf, delayed, same, solve, num, Term, Goal } from "std/logic";
const ints = schema<Int>();
const nat = (x: Term<Int>): Goal => anyOf(same(x, num(0)), delayed(() => nat(x)));
export const main: Main = Do(function* () {
  yield* print(show(solve(ints, 3, 1000, nat)));
  return yield* print(match(solve(ints, 1000, 5, nat), { ok: (_) => "ok", err: (_) => "err" }));
});
