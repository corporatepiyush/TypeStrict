// expect: a case is not handled: S
type S = { tag: "a"; n: Int } | { tag: "b"; s: string } | { tag: "c" };
const f = (s: S): Int => match(s).when(anything, (_) => true, (_) => 1).end();
export const main: Main = print(f({ tag: "c" }));
