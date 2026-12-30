// Cases told apart by a number: written, matched, compared and added to by the same number,
// whether the value's case is known where it is read or not. The same holds for a case's own
// telling field, read off what a pattern matched.
type N = { n: 0; a: Int } | { n: 1 };
type W = { kind: "add"; by: Int } | { kind: "stop" };
const f = (x: N): Int => match(x).case({ n: 0 }, (z) => z.a + z.n).else((_) => 2);
const g = (x: N): Int => x.n * 5 + 1;
const named = (x: W): string => match(x).case({ kind: "add" }, (z) => z.kind).else((_) => "stop");
const v: N = { n: 0, a: 7 };
const w: N = { n: 1 };
export const main: Main = print(f(v), f(w), g(v), g(w), v.n + 1, w.n * 5, -w.n, v.n < w.n, v === v, show(list<N>(w)), named({ kind: "add", by: 2 }));
