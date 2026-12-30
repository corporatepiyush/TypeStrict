// Symbolic Algebra, Differentiation, Simplification & Newton-Raphson Solver
// Combines:
// - Haskell Tagless-Final HKT (IdKind, ConstKind<string>, Apply<F, number>)
// - ML Nested Pattern Matching (match().case().when().else().end() + either + anything)
// - Idris Total<R> structural recursion
// - Polynomial & trig/exp differentiation (1st, 2nd, 3rd derivatives) + multi-pass simplification
// - Newton-Raphson root finding across 2,000 parametric equations

type Expr =
  | { readonly tag: "lit"; readonly n: Int }
  | { readonly tag: "coef"; readonly v: number }
  | { readonly tag: "x" }
  | { readonly tag: "neg"; readonly e: Expr }
  | { readonly tag: "add"; readonly l: Expr; readonly r: Expr }
  | { readonly tag: "sub"; readonly l: Expr; readonly r: Expr }
  | { readonly tag: "mul"; readonly l: Expr; readonly r: Expr }
  | { readonly tag: "sin"; readonly e: Expr }
  | { readonly tag: "cos"; readonly e: Expr }
  | { readonly tag: "exp"; readonly e: Expr };

const mkLit = (n: Int): Expr => ({ tag: "lit", n });
const mkCoef = (v: number): Expr => ({ tag: "coef", v });
const mkX: Expr = { tag: "x" };
const mkNeg = (e: Expr): Expr => ({ tag: "neg", e });
const mkAdd = (l: Expr, r: Expr): Expr => ({ tag: "add", l, r });
const mkSub = (l: Expr, r: Expr): Expr => ({ tag: "sub", l, r });
const mkMul = (l: Expr, r: Expr): Expr => ({ tag: "mul", l, r });
const mkSin = (e: Expr): Expr => ({ tag: "sin", e });
const mkCos = (e: Expr): Expr => ({ tag: "cos", e });
const mkExp = (e: Expr): Expr => ({ tag: "exp", e });

// Tagless-final HKT algebra over Apply<F, number>
type SymAlg<F extends Kind> = {
  readonly lit: (n: Int) => Apply<F, number>;
  readonly coef: (v: number) => Apply<F, number>;
  readonly neg: (a: Apply<F, number>) => Apply<F, number>;
  readonly add: (a: Apply<F, number>, b: Apply<F, number>) => Apply<F, number>;
  readonly sub: (a: Apply<F, number>, b: Apply<F, number>) => Apply<F, number>;
  readonly mul: (a: Apply<F, number>, b: Apply<F, number>) => Apply<F, number>;
  readonly sin: (a: Apply<F, number>) => Apply<F, number>;
  readonly cos: (a: Apply<F, number>) => Apply<F, number>;
  readonly exp: (a: Apply<F, number>) => Apply<F, number>;
};

const evalAlg: SymAlg<IdKind> = {
  lit: (n) => n.toFloat(),
  coef: (v) => v,
  neg: (a) => 0.0 - a,
  add: (a, b) => a + b,
  sub: (a, b) => a - b,
  mul: (a, b) => a * b,
  sin: (a) => a.sin(),
  cos: (a) => a.cos(),
  exp: (a) => a.exp(),
};

const printAlg: SymAlg<ConstKind<string>> = {
  lit: (n) => n.show(),
  coef: (v) => v.toFixed(2),
  neg: (a) => `(-${a})`,
  add: (a, b) => `(${a}+${b})`,
  sub: (a, b) => `(${a}-${b})`,
  mul: (a, b) => `(${a}*${b})`,
  sin: (a) => `sin(${a})`,
  cos: (a) => `cos(${a})`,
  exp: (a) => `exp(${a})`,
};

const foldExpr = <F extends Kind>(alg: SymAlg<F>, varVal: Apply<F, number>, e: Expr): Apply<F, number> => match(e, {
  lit: (k) => alg.lit(k.n),
  coef: (k) => alg.coef(k.v),
  x: () => varVal,
  neg: (u) => alg.neg(foldExpr<F>(alg, varVal, u.e)),
  add: (b) => alg.add(foldExpr<F>(alg, varVal, b.l), foldExpr<F>(alg, varVal, b.r)),
  sub: (b) => alg.sub(foldExpr<F>(alg, varVal, b.l), foldExpr<F>(alg, varVal, b.r)),
  mul: (b) => alg.mul(foldExpr<F>(alg, varVal, b.l), foldExpr<F>(alg, varVal, b.r)),
  sin: (u) => alg.sin(foldExpr<F>(alg, varVal, u.e)),
  cos: (u) => alg.cos(foldExpr<F>(alg, varVal, u.e)),
  exp: (u) => alg.exp(foldExpr<F>(alg, varVal, u.e)),
});

const evalExpr = (e: Expr, x: number): number => foldExpr<IdKind>(evalAlg, x, e);
const printExpr = (e: Expr): string => foldExpr<ConstKind<string>>(printAlg, "x", e);

const exprSize = (e: Expr): Total<Int> => match(e, {
  lit: () => 1,
  coef: () => 1,
  x: () => 1,
  neg: (u) => 1 + exprSize(u.e),
  add: (b) => 1 + exprSize(b.l) + exprSize(b.r),
  sub: (b) => 1 + exprSize(b.l) + exprSize(b.r),
  mul: (b) => 1 + exprSize(b.l) + exprSize(b.r),
  sin: (u) => 1 + exprSize(u.e),
  cos: (u) => 1 + exprSize(u.e),
  exp: (u) => 1 + exprSize(u.e),
});

// Exact symbolic differentiation d/dx with Idris Total<Expr> structural recursion
const diff = (e: Expr): Total<Expr> => match(e, {
  lit: () => mkLit(0),
  coef: () => mkLit(0),
  x: () => mkLit(1),
  neg: (u) => mkNeg(diff(u.e)),
  add: (b) => mkAdd(diff(b.l), diff(b.r)),
  sub: (b) => mkSub(diff(b.l), diff(b.r)),
  mul: (b) => mkAdd(mkMul(diff(b.l), b.r), mkMul(b.l, diff(b.r))),
  sin: (u) => mkMul(mkCos(u.e), diff(u.e)),
  cos: (u) => mkMul(mkNeg(mkSin(u.e)), diff(u.e)),
  exp: (u) => mkMul(mkExp(u.e), diff(u.e)),
});

// Single bottom-up simplification pass combining Total<Expr> + ML nested pattern matching
const simplifyOnce = (e: Expr): Total<Expr> => match(e, {
  lit: (k) => k,
  coef: (k) => k,
  x: (v) => v,
  neg: (u) => {
    const inner = simplifyOnce(u.e);
    return match(inner)
      .case({ tag: "lit", n: 0 }, () => mkLit(0))
      .case({ tag: "neg" }, (p) => p.e)
      .when({ tag: "lit" }, (p) => p.n !== 0, (p) => mkLit(0 - p.n))
      .else((v) => mkNeg(v));
  },
  add: (b) => {
    const l = simplifyOnce(b.l);
    const r = simplifyOnce(b.r);
    const node: Expr = { tag: "add", l, r };
    return match(node)
      .case({ tag: "add", l: { tag: "lit", n: 0 } }, (p) => p.r)
      .case({ tag: "add", r: { tag: "lit", n: 0 } }, (p) => p.l)
      .case({ tag: "add", l: { tag: "x" }, r: { tag: "x" } }, () => mkMul(mkLit(2), mkX))
      .when({ tag: "add", l: { tag: "lit" }, r: { tag: "lit" } }, () => true, (p) => mkLit(p.l.n + p.r.n))
      .when({ tag: "add", l: { tag: "coef" }, r: { tag: "coef" } }, () => true, (p) => mkCoef(p.l.v + p.r.v))
      .when({ tag: "add", l: { tag: "mul", l: { tag: "lit" }, r: { tag: "x" } }, r: { tag: "x" } }, () => true,
        (p) => mkMul(mkLit(p.l.l.n + 1), mkX))
      .when({ tag: "add", l: { tag: "x" }, r: { tag: "mul", l: { tag: "lit" }, r: { tag: "x" } } }, () => true,
        (p) => mkMul(mkLit(p.r.l.n + 1), mkX))
      .when({ tag: "add", l: { tag: "mul", l: { tag: "lit" }, r: { tag: "x" } }, r: { tag: "mul", l: { tag: "lit" }, r: { tag: "x" } } }, () => true,
        (p) => mkMul(mkLit(p.l.l.n + p.r.l.n), mkX))
      .else((v) => v);
  },
  sub: (b) => {
    const l = simplifyOnce(b.l);
    const r = simplifyOnce(b.r);
    const node: Expr = { tag: "sub", l, r };
    return match(node)
      .case({ tag: "sub", r: { tag: "lit", n: 0 } }, (p) => p.l)
      .case({ tag: "sub", l: { tag: "lit", n: 0 } }, (p) => mkNeg(p.r))
      .case({ tag: "sub", l: { tag: "x" }, r: { tag: "x" } }, () => mkLit(0))
      .when({ tag: "sub", l: { tag: "lit" }, r: { tag: "lit" } }, () => true, (p) => mkLit(p.l.n - p.r.n))
      .when({ tag: "sub", l: { tag: "coef" }, r: { tag: "coef" } }, () => true, (p) => mkCoef(p.l.v - p.r.v))
      .else((v) => v);
  },
  mul: (b) => {
    const l = simplifyOnce(b.l);
    const r = simplifyOnce(b.r);
    const node: Expr = { tag: "mul", l, r };
    return match(node)
      .case(either({ tag: "mul", l: { tag: "lit", n: 0 } }, { tag: "mul", r: { tag: "lit", n: 0 } }), () => mkLit(0))
      .case({ tag: "mul", l: { tag: "lit", n: 1 } }, (p) => p.r)
      .case({ tag: "mul", r: { tag: "lit", n: 1 } }, (p) => p.l)
      .when({ tag: "mul", l: { tag: "lit" } }, (p) => p.l.n === -1, (p) => mkNeg(p.r))
      .when({ tag: "mul", r: { tag: "lit" } }, (p) => p.r.n === -1, (p) => mkNeg(p.l))
      .when({ tag: "mul", l: { tag: "lit" }, r: { tag: "lit" } }, () => true, (p) => mkLit(p.l.n * p.r.n))
      .when({ tag: "mul", l: { tag: "coef" }, r: { tag: "coef" } }, () => true, (p) => mkCoef(p.l.v * p.r.v))
      .when({ tag: "mul", l: { tag: "lit" }, r: { tag: "mul", l: { tag: "lit" } } }, () => true,
        (p) => mkMul(mkLit(p.l.n * p.r.l.n), p.r.r))
      .when({ tag: "mul", l: { tag: "mul", l: { tag: "lit" } }, r: { tag: "lit" } }, () => true,
        (p) => mkMul(mkLit(p.l.l.n * p.r.n), p.l.r))
      .case({ tag: "mul", l: anything, r: anything }, (p) => p)
      .end();
  },
  sin: (u) => {
    const inner = simplifyOnce(u.e);
    return match(inner)
      .case({ tag: "lit", n: 0 }, () => mkLit(0))
      .else((v) => mkSin(v));
  },
  cos: (u) => {
    const inner = simplifyOnce(u.e);
    return match(inner)
      .case({ tag: "lit", n: 0 }, () => mkLit(1))
      .else((v) => mkCos(v));
  },
  exp: (u) => {
    const inner = simplifyOnce(u.e);
    return match(inner)
      .case({ tag: "lit", n: 0 }, () => mkLit(1))
      .else((v) => mkExp(v));
  },
});

const simplifyN = (e: Expr, passes: Int): Total<Expr> =>
  passes <= 0 ? e : simplifyN(simplifyOnce(e), passes - 1);

const powX = (deg: Int): Total<Expr> =>
  deg <= 0 ? mkLit(1) : deg === 1 ? mkX : mkMul(mkX, powX(deg - 1));

// Deep symbolic expression combining polynomial + trig/exp compositions
const buildDeepExpr = (variant: Int): Expr => {
  const c2 = 2 + (variant % 3);
  const c3 = 1 + (variant % 4);
  const poly = mkAdd(
    mkSub(mkAdd(powX(5), mkMul(mkLit(c3), powX(3))), mkMul(mkLit(c2), powX(2))),
    mkAdd(mkMul(mkLit(5), mkX), mkLit(7 + variant)),
  );
  const trig = mkMul(mkSin(mkMul(mkLit(2), mkX)), mkCos(mkAdd(mkX, mkCoef(0.1 * variant.toFloat()))));
  const expo = mkMul(mkExp(mkMul(mkCoef(0.35), mkX)), mkAdd(powX(2), mkLit(1)));
  return mkAdd(mkAdd(poly, trig), expo);
};

// Newton-Raphson solver using Tagless-Final HKT evaluator
const newton = (f: Expr, df: Expr, x: number, iters: Int): number => {
  const fx = evalExpr(f, x);
  return match(iters <= 0 || fx.abs() < 1e-12)
    .case(true, () => x)
    .case(false, () => {
      const dfx = evalExpr(df, x);
      return newton(f, df, x - fx / dfx, iters - 1);
    })
    .end();
};

type DeepStats = {
  readonly sizeSum: Int;
  readonly evalSum: number;
  readonly printLenSum: Int;
};

const runDeepSuite = (v: Int, total: Int, acc: DeepStats): DeepStats =>
  match(v >= total)
    .case(true, () => acc)
    .case(false, () => {
      const deep = buildDeepExpr(v);
      const d1 = simplifyN(diff(deep), 3);
      const d2 = simplifyN(diff(d1), 3);
      const d3 = simplifyN(diff(d2), 3);
      const xPt = 0.4 + 0.015 * v.toFloat();
      const ev = evalExpr(deep, xPt) + evalExpr(d1, xPt) + evalExpr(d2, xPt) + evalExpr(d3, xPt);
      const pLen = printExpr(deep).length() + printExpr(d1).length() + printExpr(d2).length();
      return runDeepSuite(v + 1, total, {
        sizeSum: acc.sizeSum + exprSize(deep) + exprSize(d1) + exprSize(d2) + exprSize(d3),
        evalSum: acc.evalSum + ev,
        printLenSum: acc.printLenSum + pLen,
      });
    })
    .end();

type SolverStats = {
  readonly rootSum: number;
  readonly curvSum: number;
  readonly maxRes: number;
  readonly nodeSum: Int;
  readonly printLenSum: Int;
};

const runParametric = (k: Int, total: Int, acc: SolverStats): SolverStats =>
  match(k >= total)
    .case(true, () => acc)
    .case(false, () => {
      const a3 = 2 + (k % 4);
      const a1 = 4 + (k % 5);
      const b1 = 0.25 + 0.04 * (k % 7).toFloat();
      const b2 = 0.18 + 0.03 * (k % 5).toFloat();
      const cExp = 0.25 + 0.02 * (k % 11).toFloat();
      const target = -4.0 + 0.004 * k.toFloat();

      // Strictly monotone smooth degree-5 + trig + exp equation:
      // g(x) = x^5 + a3*x^3 + a1*x + b1*sin(x) + b2*sin(0.5*x)*cos(0.5*x) + c*exp(0.1*x) - target = 0
      // g'(x) = 5x^4 + 3*a3*x^2 + a1 + (b1 + 0.5*b2)*cos(x) + 0.1*c*exp(0.1*x) > 3.2 > 0 everywhere
      const halfX = mkMul(mkCoef(0.5), mkX);
      const g = mkSub(
        mkAdd(
          mkAdd(powX(5), mkAdd(mkMul(mkLit(a3), powX(3)), mkMul(mkLit(a1), mkX))),
          mkAdd(
            mkAdd(mkMul(mkCoef(b1), mkSin(mkX)), mkMul(mkCoef(b2), mkMul(mkSin(halfX), mkCos(halfX)))),
            mkMul(mkCoef(cExp), mkExp(mkMul(mkCoef(0.1), mkX))),
          ),
        ),
        mkCoef(target),
      );
      const dg = simplifyN(diff(g), 3);
      const d2g = simplifyN(diff(dg), 2);
      const root = newton(g, dg, 0.0, 12);
      const res = evalExpr(g, root).abs();
      const curv = evalExpr(d2g, root);
      const extraPrint = k % 40 === 0 ? printExpr(dg).length() : 0;

      return runParametric(k + 1, total, {
        rootSum: acc.rootSum + root,
        curvSum: acc.curvSum + curv,
        maxRes: acc.maxRes.max(res),
        nodeSum: acc.nodeSum + exprSize(dg) + exprSize(d2g),
        printLenSum: acc.printLenSum + extraPrint,
      });
    })
    .end();

const run = (): string => {
  const deepStats = runDeepSuite(0, 120, { sizeSum: 0, evalSum: 0.0, printLenSum: 0 });
  const stats = runParametric(0, 2000, { rootSum: 0.0, curvSum: 0.0, maxRes: 0.0, nodeSum: 0, printLenSum: 0 });

  return `deep_sz=${deepStats.sizeSum.show()} deep_ev=${deepStats.evalSum.toFixed(6)} deep_plen=${deepStats.printLenSum.show()} roots=${stats.rootSum.toFixed(6)} curv=${stats.curvSum.toFixed(6)} res=${stats.maxRes.toFixed(6)} nodes=${stats.nodeSum.show()} psum=${stats.printLenSum.show()}`;
};

export const main: Main = run();
