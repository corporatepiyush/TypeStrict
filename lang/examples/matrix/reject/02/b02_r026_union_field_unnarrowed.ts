// expect: `S` has no `n`
type S = { tag: "a"; n: Int } | { tag: "b"; s: string } | { tag: "c" };
const f = (s: S): Int => s.n;
export const main: Main = print(f({ tag: "c" }));
