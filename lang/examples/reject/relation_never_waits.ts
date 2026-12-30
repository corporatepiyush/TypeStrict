// expect: `bad` refers to itself at once
import { Goal, Term, anyOf, num, same, solve } from "std/logic";
const bad = (x: Term<Int>): Goal => anyOf(same(x, num(1)), bad(x));
export const main: Main = print(match(solve(schema<Int>(), 3, 100, bad), { ok: (_) => "ok", err: (_) => "gave up" }));
