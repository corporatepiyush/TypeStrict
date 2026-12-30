// What a GADT is used for: expressions that cannot be ill-typed, with more than one meaning.
// The language of expressions is a signature over a kind F. A term is written once against it;
// `Apply<F, Int>` is an integer when evaluating and text when printing.
type Terms<F extends Kind> = {
  lit: (n: Int) => Apply<F, Int>;
  add: (a: Apply<F, Int>, b: Apply<F, Int>) => Apply<F, Int>;
  less: (a: Apply<F, Int>, b: Apply<F, Int>) => Apply<F, boolean>;
  when: (c: Apply<F, boolean>, yes: Apply<F, Int>, no: Apply<F, Int>) => Apply<F, Int>;
};

const sum = <F extends Kind>(t: Terms<F>, n: Int): Apply<F, Int> =>
  n <= 0 ? t.lit(0) : t.add(t.lit(n), sum<F>(t, n - 1));

const program = <F extends Kind>(t: Terms<F>): Apply<F, Int> =>
  t.when(t.less(sum<F>(t, 3), t.lit(5)), t.lit(0), sum<F>(t, 4));

const evaluate: Terms<IdKind> = {
  lit: (n) => n,
  add: (a, b) => a + b,
  less: (a, b) => a < b,
  when: (c, yes, no) => c ? yes : no,
};
const print_: Terms<ConstKind<string>> = {
  lit: (n) => n.show(),
  add: (a, b) => `(${a} + ${b})`,
  less: (a, b) => `${a} < ${b}`,
  when: (c, yes, no) => `if ${c} then ${yes} else ${no}`,
};

export const main: Main = print(program<IdKind>(evaluate).show(), "=", program<ConstKind<string>>(print_));
