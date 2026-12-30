// expect: this case can never match: it is covered above, or is not a shape of the value
type S = { tag: "a"; n: Int } | { tag: "b"; s: string } | { tag: "c" };
const f = (s: S): Int => match(s).case({ tag: "a" }, (x) => x.n).case({ tag: "a", n: 1 }, (_) => 0).else((_) => 1);
export const main: Main = print(f({ tag: "c" }));
