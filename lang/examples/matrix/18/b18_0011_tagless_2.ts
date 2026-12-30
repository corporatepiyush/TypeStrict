type Sig<F extends Kind> = { lit: (n: Int) => Apply<F, Int>; add: (a: Apply<F, Int>, b: Apply<F, Int>) => Apply<F, Int>; neg: (a: Apply<F, Int>) => Apply<F, Int> };
const evalS: Sig<IdKind> = { lit: (n) => n, add: (a, b) => a + b, neg: (a) => -a };
const printS: Sig<ConstKind<string>> = { lit: (n) => n.show(), add: (a, b) => `(${a} + ${b})`, neg: (a) => `-${a}` };
const prog = <F extends Kind>(s: Sig<F>): Apply<F, Int> => s.add(s.lit(5), s.add(s.add(s.add(s.lit(9), s.lit(1)), s.add(s.lit(7), s.lit(6))), s.add(s.lit(7), s.add(s.lit(0), s.lit(8)))));
export const main: Main = Do(function* () {
  yield* print(prog<IdKind>(evalS));
  return yield* print(prog<ConstKind<string>>(printS));
});
