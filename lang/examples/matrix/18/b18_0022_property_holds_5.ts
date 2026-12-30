type Ty = Between<1, 9>;
export const main: Main = Do(function* () {
  yield* print(show(counterexample((n: Ty) => n >= 1 && n <= 9)));
  yield* print(counterexample((n: Ty) => n >= 1 && n <= 9) === none());
  return yield* print(show(counterexample((n: Ty) => n >= 1 && n <= 9)));
});
