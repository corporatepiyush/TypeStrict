type Ty = List<List<boolean>>;
export const main: Main = Do(function* () {
  yield* print(show(counterexample((n: Ty) => n.len() >= 0)));
  yield* print(counterexample((n: Ty) => n.len() >= 0) === none());
  return yield* print(show(counterexample((n: Ty) => n.len() >= 0)));
});
