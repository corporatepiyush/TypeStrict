// expect: has no `show`
type S = { tag: "a" } | { tag: "b" };
const xs = list<S>({ tag: "a" });
export const main: Main = print(xs.map((s) => s.tag).show());
