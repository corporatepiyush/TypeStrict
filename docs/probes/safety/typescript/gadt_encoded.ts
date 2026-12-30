// GADT by another route: each constructor carries its own typed eval. No casts.
type Expr<T> = { eval(): T };
const lit = (n: number): Expr<number> => ({ eval: () => n });
const eq = (a: Expr<number>, b: Expr<number>): Expr<boolean> => ({ eval: () => a.eval() === b.eval() });
const r: boolean = eq(lit(1), lit(1)).eval();
console.log("eval =", r);
export {};
