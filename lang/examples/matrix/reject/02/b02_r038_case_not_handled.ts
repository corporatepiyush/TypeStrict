// expect: a case is not handled: { tag: "c"
type S = { tag: "a"; n: Int } | { tag: "b"; s: string } | { tag: "c" };
const f = (s: S): Int => match(s).case({ tag: "a" }, (x) => x.n).case({ tag: "b" }, (_) => 0).end();
export const main: Main = print(f({ tag: "c" }));
