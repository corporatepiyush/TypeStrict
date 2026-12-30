// expect: a case is not handled
type E = { tag: "lit"; n: Int } | { tag: "add"; l: E; r: E };
const f = (e: E): string => match(e).case({ tag: "lit" }, (_) => "a").case({ tag: "add", l: { tag: "lit" } }, (_) => "b").end();
export const main: Main = print(f({ tag: "lit", n: 1 }));
