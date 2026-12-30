type Ty = Option<Int>;
export const main: Main = Do(function* () {
  yield* print(show(counterexample((n: Ty) => n.map((x) => x) === n)));
  yield* print(counterexample((n: Ty) => n.map((x) => x) === n) === none());
  return yield* print(show(counterexample((n: Ty) => n.map((x) => x) === n)));
});
