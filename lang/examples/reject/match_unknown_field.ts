// expect: this case can never match
type E = { tag: "lit"; n: Int } | { tag: "add"; l: E; r: E };
const f = (e: E): string => match(e).case({ tag: "lit", m: 1 }, (_) => "a").else((_) => "c");
export const main: Main = print(f({ tag: "lit", n: 1 }));
