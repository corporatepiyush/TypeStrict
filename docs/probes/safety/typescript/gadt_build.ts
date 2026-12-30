// GADT part 1: an ill-typed syntax tree cannot be built.
type Expr<T> = { eval(): T };
const lit = (n: number): Expr<number> => ({ eval: () => n });
const eq = (a: Expr<number>, b: Expr<number>): Expr<boolean> => ({ eval: () => a.eval() === b.eval() });
eq(lit(1), eq(lit(1), lit(1)));
export {};
