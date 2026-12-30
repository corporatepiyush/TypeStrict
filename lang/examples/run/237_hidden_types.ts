// Haskell's existential types and GADTs, said with functions: a value whose type only its
// user sees, and an evaluator where each constructor carries its own typed `eval`.
type Shown = <R>(use: <T>(x: T, show_: (v: T) => string) => R) => R;
const pack = <T>(x: T, s: (v: T) => string): Shown =>
  <R>(use: <U>(x: U, show_: (v: U) => string) => R): R => use(x, s);

type Expr<T> = { eval: () => T };
const lit = (n: Int): Expr<Int> => ({ eval: () => n });
const same_ = (a: Expr<Int>, b: Expr<Int>): Expr<boolean> => ({ eval: () => a.eval() === b.eval() });
const pick_ = <T>(c: Expr<boolean>, a: Expr<T>, b: Expr<T>): Expr<T> => ({ eval: () => (c.eval() ? a.eval() : b.eval()) });

export const main: Main = print(
  pack(1, (n) => n.show())((x, s) => s(x)),
  pick_(same_(lit(1), lit(1)), lit(7), lit(8)).eval(),
);
