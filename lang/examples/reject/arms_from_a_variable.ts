// expect: write the cases of a `match` here
type S = { tag: "a" } | { tag: "b" };
const arms = { a: (): Int => 1, b: (): Int => 2 };
const pick = (s: S): Int => match(s, arms);
export const main: Main = print(pick({ tag: "a" }).show());
