type Ty = { a: Int; b: List<string> };
export const main: Main = Do(function* () {
  yield* print(show(counterexample((n: Ty) => n.b.len() >= 0)));
  yield* print(counterexample((n: Ty) => n.b.len() >= 0) === none());
  return yield* print(show(counterexample((n: Ty) => n.b.len() >= 0)));
});
