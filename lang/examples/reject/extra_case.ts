// expect: there is no case `c` here; remove this arm
type S = { tag: "a" } | { tag: "b" };
export const f = (s: S): string => match(s, { a: () => "a", b: () => "b", c: () => "c" });
