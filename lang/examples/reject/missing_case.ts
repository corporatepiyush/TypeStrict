// expect: `match` has no arm for the case `b`
type S = { tag: "a" } | { tag: "b" };
export const f = (s: S): string => match(s, { a: () => "a" });
