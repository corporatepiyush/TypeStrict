type Ty = [Int, string];
export const main: Main = Do(function* () {
  yield* print(show(counterexample((n: Ty) => n === n)));
  yield* print(counterexample((n: Ty) => n === n) === none());
  return yield* print(show(counterexample((n: Ty) => n === n)));
});
