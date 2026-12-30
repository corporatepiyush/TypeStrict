// A kind over a generic tuple, a `Do` inside a step, a literal given to `pure` in code for any
// monad, and a pair taken apart as a step gives it.
type Costed<A> = [A, Int];
interface CostKind extends OwnKind { readonly out: Costed<this["arg"]> }
const costs: Monad<CostKind> = {
  map: (x, f) => [f(x[0]), x[1]],
  pure: (value) => [value, 0],
  andThen: (x, f) => { const y = f(x[0]); return [y[0], x[1] + y[1]]; },
};
const spend = (n: Int): Costed<Int> => [n, 1];
const nested: Costed<Int> = Do(costs, function* (bind) {
  const a = yield* bind(Do(costs, function* (inner) { const b = yield* inner(spend(2)); return b * 3; }));
  const [left, right] = yield* bind(costs.pure<[Int, string]>([a, "xy"]));
  return yield* bind(spend(left + right.length()));
});
const labelled = <F extends Kind>(m: Monad<F>): Apply<F, string> => Do(m, function* (bind) {
  const word = yield* bind(m.pure("any"));
  const one = yield* bind(m.pure(1));
  return word + one.show();
});

export const main: Main = print(nested[0], nested[1], labelled(costs)[0], labelled(optionMonad).orElse(""), labelled(listMonad).len());
