// expect: every case is already handled
type S = { tag: "a"; n: Int } | { tag: "b"; s: string } | { tag: "c" };
const f = (s: S): Int => match(s).case({ tag: "a" }, (x) => x.n).case({ tag: "b" }, (_) => 0).case({ tag: "c" }, (_) => 1).else((_) => 2);
export const main: Main = print(f({ tag: "c" }));
