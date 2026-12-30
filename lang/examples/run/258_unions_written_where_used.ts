const f = (s: { tag: "a" } | { tag: "b"; n: Int }): Int => match(s, { a: () => 0, b: (b) => b.n });
export const main: Main = print(f({ tag: "a" }), f({ tag: "b", n: 2 }));
