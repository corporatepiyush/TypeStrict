const found = counterexample((n: Between<3, 9>) => n > 3);
export const main: Main = Do(function* () {
  yield* print(found.map((v) => v === 3).orElse(false));
  return yield* print(found === counterexample((n: Between<3, 9>) => n > 3));
});
