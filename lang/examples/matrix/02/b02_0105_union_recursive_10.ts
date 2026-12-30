type Expr = { tag: "lit"; n: Int } | { tag: "neg"; e: Expr } | { tag: "add"; l: Expr; r: Expr } | { tag: "mul"; l: Expr; r: Expr };
const ev = (e: Expr): Int => match(e, { lit: (x) => x.n, neg: (x) => -ev(x.e), add: (x) => ev(x.l) + ev(x.r), mul: (x) => ev(x.l) * ev(x.r) });
const pretty = (e: Expr): string => match(e, { lit: (x) => x.n.show(), neg: (x) => `-(${pretty(x.e)})`, add: (x) => `(${pretty(x.l)} + ${pretty(x.r)})`, mul: (x) => `(${pretty(x.l)} * ${pretty(x.r)})` });
const simp = (e: Expr): Expr => match(e)
  .case({ tag: "add", l: { tag: "lit", n: 0 } }, ({ r }) => simp(r))
  .case(either({ tag: "mul", l: { tag: "lit", n: 0 } }, { tag: "mul", r: { tag: "lit", n: 0 } }), (_): Expr => ({ tag: "lit", n: 0 }))
  .case({ tag: "neg", e: { tag: "neg" } }, (x) => simp(x.e.e))
  .case({ tag: "lit" }, (x): Expr => x)
  .case({ tag: "neg" }, (x): Expr => ({ tag: "neg", e: simp(x.e) }))
  .case({ tag: "add" }, (x): Expr => ({ tag: "add", l: simp(x.l), r: simp(x.r) }))
  .case({ tag: "mul" }, (x): Expr => ({ tag: "mul", l: simp(x.l), r: simp(x.r) }))
  .end();
export const main: Main = Do(function* () {
const e: Expr = { tag: "mul", l: { tag: "mul", l: { tag: "neg", e: { tag: "neg", e: { tag: "lit", n: -2 } } }, r: { tag: "add", l: { tag: "mul", l: { tag: "lit", n: 1 }, r: { tag: "lit", n: -3 } }, r: { tag: "neg", e: { tag: "lit", n: -3 } } } }, r: { tag: "add", l: { tag: "mul", l: { tag: "add", l: { tag: "lit", n: 1 }, r: { tag: "lit", n: -4 } }, r: { tag: "lit", n: 0 } }, r: { tag: "neg", e: { tag: "add", l: { tag: "lit", n: -3 }, r: { tag: "lit", n: 5 } } } } };
  yield* print(ev(e));
  yield* print(pretty(e));
  yield* print(show(simp(e)));
  yield* print(ev(simp(e)));
  yield* print(simp(e) === e);
  return yield* print(show(e));
});
