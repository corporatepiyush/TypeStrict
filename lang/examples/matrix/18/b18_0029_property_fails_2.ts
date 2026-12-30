const found = counterexample((n: List<Int>) => n.len() < 2);
export const main: Main = Do(function* () {
  yield* print(found.map((v) => v.len() >= 2).orElse(false));
  return yield* print(found === counterexample((n: List<Int>) => n.len() < 2));
});
