// A monad of the program's own: a counter threaded through a calculation. The kind says what
// type it gives, the one `Monad` of the kind says how its steps follow each other, and `Do`
// writes them in order. Code generic over `Monad<F>` works for it and for `Option` alike.
type State<A> = { readonly run: (s: Int) => { readonly value: A; readonly next: Int } };
interface StateKind extends OwnKind { readonly out: State<this["arg"]> }

const stateMonad: Monad<StateKind> = {
  map: (m, f) => ({ run: (s) => {
    const r = m.run(s);
    return { value: f(r.value), next: r.next };
  } }),
  pure: (value) => ({ run: (s) => ({ value, next: s }) }),
  andThen: (m, f) => ({ run: (s) => {
    const r = m.run(s);
    return f(r.value).run(r.next);
  } }),
};
const tick: State<Int> = { run: (s) => ({ value: s, next: s + 1 }) };
const label: State<string> = { run: (s) => ({ value: "n", next: s }) };

const twice = <F extends Kind>(m: Monad<F>, v: Apply<F, Int>): Apply<F, Int> =>
  m.andThen(v, (a) => m.andThen(v, (b) => m.pure(a + b)));

const numbered: State<string> = Do(stateMonad, function* (bind) {
  const a = yield* bind(tick);
  const word = yield* bind(label);
  const b = yield* bind(tick);
  const sum = a + b;
  return join(list(word, a.show(), b.show(), sum.show()), "-");
});
const counted = twice(stateMonad, tick);
const option = twice(optionMonad, some(4));
const pairs: List<Int> = Do(listMonad, function* (bind) {
  const x = yield* bind(list(1, 2));
  const y = yield* bind(list(10, 20));
  return x + y;
});

export const main: Main = print(numbered.run(5).value, counted.run(1).value, stateMonad.map(tick, (n) => n * 7).run(6).value, option.orElse(0), pairs.sum());
