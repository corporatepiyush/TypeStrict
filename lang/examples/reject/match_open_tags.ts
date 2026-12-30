// expect: `match` needs a union whose `tag` values are literals
type S = { tag: string };
export const f = (s: S): string => match(s, { a: () => "a" });
