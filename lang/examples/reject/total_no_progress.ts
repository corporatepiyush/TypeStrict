// expect: cannot see that
type T = { tag: "leaf" } | { tag: "node"; left: T };
export const size = (t: T): Total<Int> => match(t, { leaf: () => 1, node: (n) => size(n) });
