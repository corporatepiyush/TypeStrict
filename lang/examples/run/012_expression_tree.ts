type Expr =
  | { tag: "num"; value: Int }
  | { tag: "add"; left: Expr; right: Expr }
  | { tag: "mul"; left: Expr; right: Expr }
  | { tag: "neg"; inner: Expr };
const evaluate = (e: Expr): Int => match(e, {
  num: (n) => n.value,
  add: (a) => evaluate(a.left) + evaluate(a.right),
  mul: (m) => evaluate(m.left) * evaluate(m.right),
  neg: (n) => (0) - evaluate(n.inner),
});
const render = (e: Expr): string => match(e, {
  num: (n) => n.value.show(),
  add: (a) => "(" + render(a.left) + " + " + render(a.right) + ")",
  mul: (m) => render(m.left) + " * " + render(m.right),
  neg: (n) => "-" + render(n.inner),
});
const tree: Expr = { tag: "mul", left: { tag: "add", left: { tag: "num", value: 2 }, right: { tag: "num", value: 3 } }, right: { tag: "neg", inner: { tag: "num", value: 4 } } };
export const main: Main = print(render(tree), "=", evaluate(tree).show());
