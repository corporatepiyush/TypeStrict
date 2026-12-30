// What a kind's values are besides steps: compared, shown, stored, carried out of a scope; a kind
// over a type with a second argument fixed; a generic function calling another for the program's
// own monad; and a schema read into a step.
type Named<N, A> = { readonly name: N; readonly value: A };
interface NamedKind extends OwnKind { readonly out: Named<string, this["arg"]> }
const named: Monad<NamedKind> = {
  map: (x, f) => ({ name: x.name, value: f(x.value) }),
  pure: (value) => ({ name: "", value }),
  andThen: (x, f) => { const y = f(x.value); return { name: x.name + y.name, value: y.value }; },
};
const inner = <F extends Kind>(m: Monad<F>, v: Apply<F, Int>): Apply<F, Int> => m.map(v, (x) => x + 1);
const outer = <F extends Kind>(m: Monad<F>, v: Apply<F, Int>): Apply<F, Int> => inner(m, inner(m, v));
const tag = (s: string, n: Int): Named<string, Int> => ({ name: s, value: n });
const two: Named<string, Int> = Do(named, function* (bind) {
  const a = yield* bind(tag("a", 1));
  const b = yield* bind(tag("b", 2));
  return a + b;
});

export const main: Main = Do(function* () {
  const kept = yield* atomically(ref(named.pure(1)));
  const made = yield* scoped((s) => pure(named.pure(2)));
  const held = yield* atomically(kept.read());
  yield* print(two.name, two.value, outer(named, two).value, outer(optionMonad, some(1)).orElse(0));
  return yield* print(named.pure(1) === named.pure(1), made.value + held.value, show(named.pure(3)));
});
