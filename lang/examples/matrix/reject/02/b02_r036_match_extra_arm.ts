// expect: there is no case `d` here
type S = { tag: "a"; n: Int } | { tag: "b"; s: string } | { tag: "c" };
const f = (s: S): Int => match(s, { a: (x) => x.n, b: (_) => 0, c: () => 1, d: () => 2 });
export const main: Main = print(f({ tag: "c" }));
