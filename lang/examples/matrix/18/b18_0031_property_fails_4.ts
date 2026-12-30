const found = counterexample((n: boolean) => n);
export const main: Main = Do(function* () {
  yield* print(found.map((v) => !v).orElse(false));
  return yield* print(found === counterexample((n: boolean) => n));
});
