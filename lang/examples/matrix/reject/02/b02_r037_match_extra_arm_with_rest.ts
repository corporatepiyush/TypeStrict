// expect: there is no case `d` here
type S = { tag: "a"; n: Int } | { tag: "b"; s: string } | { tag: "c" };
const f = (s: S): Int => match(s, { d: () => 2, _: () => 0 });
export const main: Main = print(f({ tag: "c" }));
