// expect: is not one here
type S = { tag: "a"; n: Int } | { tag: "b"; n: Int };
const f = (s: S): S => field(s, (x) => x.n).set(2);
export const main: Main = print(show(f({ tag: "a", n: 1 })));
