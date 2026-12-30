// JS twin for symbolic_cas.ts
const mkLit = (n) => ({ tag: "lit", n });
const mkCoef = (v) => ({ tag: "coef", v });
const mkX = { tag: "x" };
const mkNeg = (e) => ({ tag: "neg", e });
const mkAdd = (l, r) => ({ tag: "add", l, r });
const mkSub = (l, r) => ({ tag: "sub", l, r });
const mkMul = (l, r) => ({ tag: "mul", l, r });
const mkSin = (e) => ({ tag: "sin", e });
const mkCos = (e) => ({ tag: "cos", e });
const mkExp = (e) => ({ tag: "exp", e });

function evalExpr(e, x) {
  switch (e.tag) {
    case "lit": return e.n;
    case "coef": return e.v;
    case "x": return x;
    case "neg": return -evalExpr(e.e, x);
    case "add": return evalExpr(e.l, x) + evalExpr(e.r, x);
    case "sub": return evalExpr(e.l, x) - evalExpr(e.r, x);
    case "mul": return evalExpr(e.l, x) * evalExpr(e.r, x);
    case "sin": return Math.sin(evalExpr(e.e, x));
    case "cos": return Math.cos(evalExpr(e.e, x));
    case "exp": return Math.exp(evalExpr(e.e, x));
  }
}

function printExpr(e) {
  switch (e.tag) {
    case "lit": return String(e.n);
    case "coef": return e.v.toFixed(2);
    case "x": return "x";
    case "neg": return `(-${printExpr(e.e)})`;
    case "add": return `(${printExpr(e.l)}+${printExpr(e.r)})`;
    case "sub": return `(${printExpr(e.l)}-${printExpr(e.r)})`;
    case "mul": return `(${printExpr(e.l)}*${printExpr(e.r)})`;
    case "sin": return `sin(${printExpr(e.e)})`;
    case "cos": return `cos(${printExpr(e.e)})`;
    case "exp": return `exp(${printExpr(e.e)})`;
  }
}

function exprSize(e) {
  switch (e.tag) {
    case "lit":
    case "coef":
    case "x":
      return 1;
    case "neg":
    case "sin":
    case "cos":
    case "exp":
      return 1 + exprSize(e.e);
    case "add":
    case "sub":
    case "mul":
      return 1 + exprSize(e.l) + exprSize(e.r);
  }
}

function diff(e) {
  switch (e.tag) {
    case "lit":
    case "coef":
      return mkLit(0);
    case "x":
      return mkLit(1);
    case "neg":
      return mkNeg(diff(e.e));
    case "add":
      return mkAdd(diff(e.l), diff(e.r));
    case "sub":
      return mkSub(diff(e.l), diff(e.r));
    case "mul":
      return mkAdd(mkMul(diff(e.l), e.r), mkMul(e.l, diff(e.r)));
    case "sin":
      return mkMul(mkCos(e.e), diff(e.e));
    case "cos":
      return mkMul(mkNeg(mkSin(e.e)), diff(e.e));
    case "exp":
      return mkMul(mkExp(e.e), diff(e.e));
  }
}

function simplifyOnce(e) {
  switch (e.tag) {
    case "lit":
    case "coef":
    case "x":
      return e;
    case "neg": {
      const inner = simplifyOnce(e.e);
      if (inner.tag === "lit" && inner.n === 0) return mkLit(0);
      if (inner.tag === "neg") return inner.e;
      if (inner.tag === "lit" && inner.n !== 0) return mkLit(-inner.n);
      return mkNeg(inner);
    }
    case "add": {
      const l = simplifyOnce(e.l);
      const r = simplifyOnce(e.r);
      if (l.tag === "lit" && l.n === 0) return r;
      if (r.tag === "lit" && r.n === 0) return l;
      if (l.tag === "x" && r.tag === "x") return mkMul(mkLit(2), mkX);
      if (l.tag === "lit" && r.tag === "lit") return mkLit(l.n + r.n);
      if (l.tag === "coef" && r.tag === "coef") return mkCoef(l.v + r.v);
      if (l.tag === "mul" && l.l.tag === "lit" && l.r.tag === "x" && r.tag === "x") {
        return mkMul(mkLit(l.l.n + 1), mkX);
      }
      if (l.tag === "x" && r.tag === "mul" && r.l.tag === "lit" && r.r.tag === "x") {
        return mkMul(mkLit(r.l.n + 1), mkX);
      }
      if (l.tag === "mul" && l.l.tag === "lit" && l.r.tag === "x" &&
          r.tag === "mul" && r.l.tag === "lit" && r.r.tag === "x") {
        return mkMul(mkLit(l.l.n + r.l.n), mkX);
      }
      return mkAdd(l, r);
    }
    case "sub": {
      const l = simplifyOnce(e.l);
      const r = simplifyOnce(e.r);
      if (r.tag === "lit" && r.n === 0) return l;
      if (l.tag === "lit" && l.n === 0) return mkNeg(r);
      if (l.tag === "x" && r.tag === "x") return mkLit(0);
      if (l.tag === "lit" && r.tag === "lit") return mkLit(l.n - r.n);
      if (l.tag === "coef" && r.tag === "coef") return mkCoef(l.v - r.v);
      return mkSub(l, r);
    }
    case "mul": {
      const l = simplifyOnce(e.l);
      const r = simplifyOnce(e.r);
      if ((l.tag === "lit" && l.n === 0) || (r.tag === "lit" && r.n === 0)) return mkLit(0);
      if (l.tag === "lit" && l.n === 1) return r;
      if (r.tag === "lit" && r.n === 1) return l;
      if (l.tag === "lit" && l.n === -1) return mkNeg(r);
      if (r.tag === "lit" && r.n === -1) return mkNeg(l);
      if (l.tag === "lit" && r.tag === "lit") return mkLit(l.n * r.n);
      if (l.tag === "coef" && r.tag === "coef") return mkCoef(l.v * r.v);
      if (l.tag === "lit" && r.tag === "mul" && r.l.tag === "lit") {
        return mkMul(mkLit(l.n * r.l.n), r.r);
      }
      if (l.tag === "mul" && l.l.tag === "lit" && r.tag === "lit") {
        return mkMul(mkLit(l.l.n * r.n), l.r);
      }
      return mkMul(l, r);
    }
    case "sin": {
      const inner = simplifyOnce(e.e);
      return inner.tag === "lit" && inner.n === 0 ? mkLit(0) : mkSin(inner);
    }
    case "cos": {
      const inner = simplifyOnce(e.e);
      return inner.tag === "lit" && inner.n === 0 ? mkLit(1) : mkCos(inner);
    }
    case "exp": {
      const inner = simplifyOnce(e.e);
      return inner.tag === "lit" && inner.n === 0 ? mkLit(1) : mkExp(inner);
    }
  }
}

function simplifyN(e, passes) {
  let cur = e;
  for (let i = 0; i < passes; i++) cur = simplifyOnce(cur);
  return cur;
}

function powX(deg) {
  if (deg <= 0) return mkLit(1);
  if (deg === 1) return mkX;
  return mkMul(mkX, powX(deg - 1));
}

function buildDeepExpr(variant) {
  const c2 = 2 + (variant % 3);
  const c3 = 1 + (variant % 4);
  const poly = mkAdd(
    mkSub(mkAdd(powX(5), mkMul(mkLit(c3), powX(3))), mkMul(mkLit(c2), powX(2))),
    mkAdd(mkMul(mkLit(5), mkX), mkLit(7 + variant)),
  );
  const trig = mkMul(mkSin(mkMul(mkLit(2), mkX)), mkCos(mkAdd(mkX, mkCoef(0.1 * variant))));
  const expo = mkMul(mkExp(mkMul(mkCoef(0.35), mkX)), mkAdd(powX(2), mkLit(1)));
  return mkAdd(mkAdd(poly, trig), expo);
}

function newton(f, df, x0, iters) {
  let x = x0;
  for (let i = 0; i <= iters; i++) {
    const fx = evalExpr(f, x);
    if (i === iters || Math.abs(fx) < 1e-12) return x;
    const dfx = evalExpr(df, x);
    x -= fx / dfx;
  }
  return x;
}

let deepSizeSum = 0, deepEvalSum = 0.0, deepPrintLenSum = 0;
for (let v = 0; v < 120; v++) {
  const deep = buildDeepExpr(v);
  const d1 = simplifyN(diff(deep), 3);
  const d2 = simplifyN(diff(d1), 3);
  const d3 = simplifyN(diff(d2), 3);
  const xPt = 0.4 + 0.015 * v;
  deepSizeSum += exprSize(deep) + exprSize(d1) + exprSize(d2) + exprSize(d3);
  deepEvalSum += evalExpr(deep, xPt) + evalExpr(d1, xPt) + evalExpr(d2, xPt) + evalExpr(d3, xPt);
  deepPrintLenSum += printExpr(deep).length + printExpr(d1).length + printExpr(d2).length;
}

let rootSum = 0.0, curvSum = 0.0, maxRes = 0.0, nodeSum = 0, printLenSum = 0;
for (let k = 0; k < 2000; k++) {
  const a3 = 2 + (k % 4);
  const a1 = 4 + (k % 5);
  const b1 = 0.25 + 0.04 * (k % 7);
  const b2 = 0.18 + 0.03 * (k % 5);
  const cExp = 0.25 + 0.02 * (k % 11);
  const target = -4.0 + 0.004 * k;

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
  const res = Math.abs(evalExpr(g, root));
  const curv = evalExpr(d2g, root);
  rootSum += root;
  curvSum += curv;
  if (res > maxRes) maxRes = res;
  nodeSum += exprSize(dg) + exprSize(d2g);
  if (k % 40 === 0) printLenSum += printExpr(dg).length;
}

console.log(
  `deep_sz=${deepSizeSum} deep_ev=${deepEvalSum.toFixed(6)} deep_plen=${deepPrintLenSum} roots=${rootSum.toFixed(6)} curv=${curvSum.toFixed(6)} res=${maxRes.toFixed(6)} nodes=${nodeSum} psum=${printLenSum}`,
);
