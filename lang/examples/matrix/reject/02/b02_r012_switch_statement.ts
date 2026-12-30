// expect: `switch` does not exist
type S = { tag: "a"; n: Int } | { tag: "b"; s: string } | { tag: "c" };
const f = (s: S): Int => { switch (s.tag) { case "a": return 1; default: return 2; } };
export const main: Main = print(f({ tag: "c" }));
