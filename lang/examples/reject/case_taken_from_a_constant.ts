// expect: name the union in the call
type E = { tag: "add"; l: Int; r: Int } | { tag: "lit"; v: Int };
const start: E = { tag: "add", l: 1, r: 2 };
export const main: Main = print(show(list(start).append({ tag: "lit", v: 1 })));
