// Haskell tagless-final HKT (IdKind + ConstKind<string>) + ML nested pattern matching
// (match().case().when().else().end() + either/anything) + Idris Total<R> + derive + field lenses.
type Expr =
  | { readonly tag: "lit"; readonly n: Int }
  | { readonly tag: "neg"; readonly e: Expr }
  | { readonly tag: "add"; readonly l: Expr; readonly r: Expr }
  | { readonly tag: "mul"; readonly l: Expr; readonly r: Expr };

type Alg<F extends Kind> = {
  readonly lit: (n: Int) => Apply<F, Int>;
  readonly neg: (x: Apply<F, Int>) => Apply<F, Int>;
  readonly add: (x: Apply<F, Int>, y: Apply<F, Int>) => Apply<F, Int>;
  readonly mul: (x: Apply<F, Int>, y: Apply<F, Int>) => Apply<F, Int>;
};

const mkLit = (n: Int): Expr => ({ tag: "lit", n });
const mkNeg = (e: Expr): Expr => ({ tag: "neg", e });

const evalAlg: Alg<IdKind> = {
  lit: (n) => n,
  neg: (x) => 0 - x,
  add: (x, y) => x + y,
  mul: (x, y) => x * y,
};

const showAlg: Alg<ConstKind<string>> = {
  lit: (n) => n.show(),
  neg: (x) => `(-${x})`,
  add: (x, y) => `(${x}+${y})`,
  mul: (x, y) => `(${x}*${y})`,
};

const foldExpr = <F extends Kind>(alg: Alg<F>, e: Expr): Apply<F, Int> => match(e, {
  lit: (x) => alg.lit(x.n),
  neg: (x) => alg.neg(foldExpr<F>(alg, x.e)),
  add: (x) => alg.add(foldExpr<F>(alg, x.l), foldExpr<F>(alg, x.r)),
  mul: (x) => alg.mul(foldExpr<F>(alg, x.l), foldExpr<F>(alg, x.r)),
});

const depth = (e: Expr): Total<Int> => match(e, {
  lit: () => 1,
  neg: (x) => 1 + depth(x.e),
  add: (x) => 1 + depth(x.l).max(depth(x.r)),
  mul: (x) => 1 + depth(x.l).max(depth(x.r)),
});

const simplify = (e: Expr): Total<Expr> => match(e, {
  lit: (x) => x,
  neg: (x) => {
    const inner = simplify(x.e);
    return match(inner)
      .case({ tag: "lit", n: 0 }, () => mkLit(0))
      .case({ tag: "neg" }, (n) => n.e)
      .else((v) => mkNeg(v));
  },
  add: (x) => {
    const l = simplify(x.l);
    const r = simplify(x.r);
    const pair: Expr = { tag: "add", l, r };
    return match(pair)
      .case({ tag: "add", l: { tag: "lit", n: 0 } }, (p) => p.r)
      .case({ tag: "add", r: { tag: "lit", n: 0 } }, (p) => p.l)
      .when({ tag: "add", l: { tag: "lit" }, r: { tag: "lit" } }, () => true, (p) => mkLit(p.l.n + p.r.n))
      .else((v) => v);
  },
  mul: (x) => {
    const l = simplify(x.l);
    const r = simplify(x.r);
    const pair: Expr = { tag: "mul", l, r };
    return match(pair)
      .case(either({ tag: "mul", l: { tag: "lit", n: 0 } }, { tag: "mul", r: { tag: "lit", n: 0 } }), () => mkLit(0))
      .case({ tag: "mul", l: { tag: "lit", n: 1 } }, (p) => p.r)
      .case({ tag: "mul", r: { tag: "lit", n: 1 } }, (p) => p.l)
      .case({ tag: "mul", l: anything, r: anything }, (p) => p)
      .end();
  },
});

type RecordBox = { readonly label: string; readonly stats: { readonly count: Int; readonly val: Int } };
const boxOrd: Ord<RecordBox> & Show<RecordBox> = derive<RecordBox>();

const raw: Expr = {
  tag: "add",
  l: { tag: "mul", l: { tag: "lit", n: 1 }, r: { tag: "add", l: { tag: "lit", n: 0 }, r: { tag: "lit", n: 7 } } },
  r: { tag: "neg", e: { tag: "neg", e: { tag: "add", l: { tag: "lit", n: 3 }, r: { tag: "mul", l: { tag: "lit", n: 0 }, r: { tag: "lit", n: 99 } } } } },
};
const simp = simplify(raw);
const b0: RecordBox = { label: "r", stats: { count: 1, val: foldExpr<IdKind>(evalAlg, simp) } };
const b1 = field(b0, (b) => b.stats.count).update((c) => c + 4);

export const main: Main = print(
  foldExpr<IdKind>(evalAlg, raw).show(),
  foldExpr<IdKind>(evalAlg, simp).show(),
  foldExpr<ConstKind<string>>(showAlg, simp),
  depth(raw).show(),
  depth(simp).show(),
  boxOrd.equals(b0, b1),
  b1.stats.count.show(),
);
