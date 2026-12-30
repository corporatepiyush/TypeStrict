type Ty = string;
export const main: Main = Do(function* () {
  yield* print(show(counterexample((n: Ty) => n.trim().trim() === n.trim())));
  yield* print(counterexample((n: Ty) => n.trim().trim() === n.trim()) === none());
  return yield* print(show(counterexample((n: Ty) => n.trim().trim() === n.trim())));
});
