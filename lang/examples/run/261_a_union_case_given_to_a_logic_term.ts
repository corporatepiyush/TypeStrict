import { known, same, solve } from "std/logic";
type E = { tag: "add"; l: Int; r: Int } | { tag: "lit"; v: Int };
const es = schema<E>();
export const main: Main = print(show(solve(es, 5, 1000, (e) => same(e, known(es, { tag: "lit", v: 8 })))));
