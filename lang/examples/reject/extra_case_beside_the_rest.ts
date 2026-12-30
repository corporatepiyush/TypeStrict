// expect: there is no case `c` here
type S = { tag: "a" } | { tag: "b" };
export const f = (s: S): string => match(s, { c: () => "c", _: () => "other" });
export const main: Main = print(f({ tag: "a" }));
