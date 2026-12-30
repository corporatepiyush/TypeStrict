type Small = { tag: "a" };
type Big = { tag: "a" } | { tag: "b" };
const name = (s: Big): string => match(s, { a: () => "a", b: () => "b" });
const small: Small = { tag: "a" };
export const main: Main = print(name(small));
