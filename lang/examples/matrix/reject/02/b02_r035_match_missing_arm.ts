// expect: `match` has no arm for the case `c`
type S = { tag: "a"; n: Int } | { tag: "b"; s: string } | { tag: "c" };
const f = (s: S): Int => match(s, { a: (x) => x.n, b: (_) => 0 });
export const main: Main = print(f({ tag: "c" }));
