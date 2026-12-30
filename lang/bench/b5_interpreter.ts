type Expr = { tag: "num"; value: Int } | { tag: "add"; left: Expr; right: Expr } | { tag: "mul"; left: Expr; right: Expr };
const evaluate = (e: Expr): Int => match(e, {
  num: (n) => n.value,
  add: (a) => evaluate(a.left).addWrapping(evaluate(a.right)),
  mul: (m) => evaluate(m.left).addWrapping(evaluate(m.right)),
});
const build = (depth: Int): Expr => depth === 0 ? { tag: "num", value: 1 } : { tag: "add", left: build(depth - 1), right: { tag: "mul", left: build(depth - 1), right: { tag: "num", value: 2 } } };
const tree = build(16);
const repeat = (i: Int, total: Int): Int => i === 0 ? total : repeat(i - 1, total.addWrapping(evaluate(tree)));
export const main: Main = print(repeat(30, 0).show());
