const twice = <F extends Kind>(m: Monad<F>, v: Apply<F, Int>): Apply<F, Int> => m.andThen(v, (x) => m.pure(x * 2));
const tag_ = <F extends Kind>(f: Monad<F>, v: Apply<F, Int>): Apply<F, string> => f.map(v, (x) => `v${x}`);
const both_ = <F extends Kind>(m: Monad<F>, a: Apply<F, Int>, b: Apply<F, Int>): Apply<F, Int> => m.andThen(a, (x) => m.map(b, (y) => x * 100 + y));
export const main: Main = Do(function* () {
const xs = list<Int>(0, 7, 4);
const ys = list<Int>(0, 5);
  yield* print(show(twice<OptionKind>(optionMonad, some(3))));
  yield* print(show(twice<OptionKind>(optionMonad, none<Int>())));
  yield* print(show(twice<ListKind>(listMonad, xs)));
  yield* print(show(tag_<OptionKind>(optionMonad, some(-2))));
  yield* print(show(tag_<ListKind>(listMonad, ys)));
  yield* print(show(both_<OptionKind>(optionMonad, some(3), some(-2))));
  yield* print(show(both_<OptionKind>(optionMonad, some(3), none<Int>())));
  yield* print(show(both_<ListKind>(listMonad, xs, ys)));
  yield* print(show(listMonad.pure(3)));
  yield* print(show(optionMonad.pure("p")));
  return yield* print(show(listMonad.map(xs, (x) => x + 1)));
});
