// Nested patterns on a syntax tree. The chain is refused unless every shape of `Expr` is
// handled, and any case that an earlier one already covers is refused too.
type Expr =
  | { tag: "lit"; n: Int }
  | { tag: "add"; l: Expr; r: Expr }
  | { tag: "mul"; l: Expr; r: Expr }
  | { tag: "neg"; inner: Expr };
const lit = (n: Int): Expr => ({ tag: "lit", n });
const simplify = (e: Expr): Expr => match(e)
  .case({ tag: "add", l: { tag: "lit", n: 0 } }, ({ r }) => simplify(r))
  .case({ tag: "add", r: { tag: "lit", n: 0 } }, ({ l }) => simplify(l))
  .case({ tag: "mul", l: { tag: "lit", n: 1 } }, ({ r }) => simplify(r))
  .case(either({ tag: "mul", l: { tag: "lit", n: 0 } }, { tag: "mul", r: { tag: "lit", n: 0 } }), (_) => lit(0))
  .case({ tag: "neg", inner: { tag: "neg" } }, (v) => simplify(v.inner.inner))
  .case({ tag: "add" }, ({ l, r }): Expr => ({ tag: "add", l: simplify(l), r: simplify(r) }))
  .case({ tag: "mul" }, ({ l, r }): Expr => ({ tag: "mul", l: simplify(l), r: simplify(r) }))
  .case({ tag: "neg" }, ({ inner }): Expr => ({ tag: "neg", inner: simplify(inner) }))
  .case({ tag: "lit" }, (v) => v)
  .end();
const show = (e: Expr): string => match(e)
  .when({ tag: "lit" }, (v) => v.n < 0, (v) => `(${v.n.show()})`)
  .case({ tag: "lit" }, (v) => v.n.show())
  .case({ tag: "add" }, ({ l, r }) => `${show(l)} + ${show(r)}`)
  .case({ tag: "mul" }, ({ l, r }) => `${show(l)} * ${show(r)}`)
  .case({ tag: "neg", inner: { tag: "lit" } }, ({ inner }) => `-${inner.n.show()}`)
  .case({ tag: "neg" }, ({ inner }) => `-[${show(inner)}]`)
  .end();
export const main: Main = Do(function* () {
  const e: Expr = { tag: "add", l: lit(0), r: { tag: "mul", l: lit(1), r: { tag: "neg", inner: { tag: "neg", inner: { tag: "add", l: lit(2), r: lit(-3) } } } } };
  yield* print(show(e));
  yield* print(show(simplify(e)));
  return unit;
});
