const found = counterexample((n: Int) => n === 0);
export const main: Main = Do(function* () {
  yield* print(found.map((v) => v !== 0).orElse(false));
  return yield* print(found === counterexample((n: Int) => n === 0));
});
