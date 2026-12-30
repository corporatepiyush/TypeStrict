// Haskell HKT custom Monad (OwnKind + Do(monad, ...)) combined with Idris Vec<T, N>,
// Fin<N>, withVec, Between<1, 10>, Once<T> linear tokens, and Total<R> recursion.
type Step<A> = { readonly run: (acc: Int) => { readonly value: A; readonly next: Int } };
interface StepKind extends OwnKind { readonly out: Step<this["arg"]> }

const stepMonad: Monad<StepKind> = {
  map: (m, f) => ({ run: (s) => { const r = m.run(s); return { value: f(r.value), next: r.next }; } }),
  pure: (value) => ({ run: (s) => ({ value, next: s }) }),
  andThen: (m, f) => ({ run: (s) => { const r = m.run(s); return f(r.value).run(r.next); } }),
};

const addAcc = (d: Int): Step<Int> => ({ run: (s) => ({ value: s + d, next: s + d }) });

const repeatTwice = <F extends Kind>(m: Monad<F>, x: Apply<F, Int>): Apply<F, Int> =>
  m.andThen(x, (a) => m.andThen(x, (b) => m.pure(a + b)));

type Permit = { readonly delta: Between<1, 10> };
const consumePermit = (flag: boolean, p: Once<Permit>): Int =>
  flag ? p.take().delta : p.take().delta + 1;

const tri = (n: Int): Total<Int> => n <= 0 ? 0 : n + tri(n - 1);

const weights = vec(3, 5, 7, 11);

const lookupVec = (idx: Int): Int =>
  withVec(weights.toList(), (v) =>
    match(v.check(idx), {
      some: (f) => v.get(f.value),
      none: () => 0,
    }),
  );

const program: Step<Int> = Do(stepMonad, function* (bind) {
  const b1 = between<1, 10>(4).orElse(1);
  const b2 = between<1, 10>(6).orElse(1);
  const p1 = once<Permit>({ delta: b1 });
  const a = yield* bind(addAcc(consumePermit(true, p1) + weights.nth(2)));
  const p2 = once<Permit>({ delta: b2 });
  const b = yield* bind(addAcc(consumePermit(false, p2) + lookupVec(1)));
  return a + b + tri(5);
});

const optRes = repeatTwice(optionMonad, some(9)).orElse(0);
const listRes = repeatTwice(listMonad, list(2, 3)).sum();
const stRes = repeatTwice(stepMonad, addAcc(5)).run(10);

export const main: Main = print(
  program.run(0).value.show(),
  program.run(0).next.show(),
  optRes.show(),
  listRes.show(),
  stRes.value.show(),
  stRes.next.show(),
);
