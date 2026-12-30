// expect: expected `"a" | "b" | "c"`, but this is `"zz"`
type S = { tag: "a"; n: Int } | { tag: "b"; s: string } | { tag: "c" };
const f = (s: S): Int => match(s, { a: (x) => x.n, _: () => 0 });
export const main: Main = print(f({ tag: "zz" }));
