// A property is tried on values made up from its type, checked types included. `none()` means it
// held every time; otherwise the value it failed for is given back.
type Shape = { tag: "circle"; r: Between<1, 9> } | { tag: "rect"; w: Between<1, 9>; h: Between<1, 9> };
type Tree = { tag: "leaf" } | { tag: "node"; l: Tree; r: Tree };

const area = (s: Shape): Int => match(s, { circle: (c) => 3 * c.r * c.r, rect: (r) => r.w * r.h });
const leaves = (t: Tree): Int => match(t, { leaf: () => 1, node: (n) => leaves(n.l) + leaves(n.r) });
const nodes = (t: Tree): Int => match(t, { leaf: () => 0, node: (n) => 1 + nodes(n.l) + nodes(n.r) });

export const main: Main = print(
  show(counterexample((n: Int) => n + 0 === n)),
  show(counterexample((xs: List<Int>) => xs.reverse().reverse() === xs)),
  counterexample((s: Shape) => area(s) > 0).map((_) => "failed").orElse("every shape has an area"),
  counterexample((t: Tree) => leaves(t) === nodes(t) + 1).map((_) => "failed").orElse("leaves are one more than nodes"),
  counterexample((n: Int) => n < 10).map((n) => n >= 10).orElse(false),
  counterexample(([a, b]: [Int, Int]) => a - b === b - a).map(([a, b]) => a !== b).orElse(false),
);
