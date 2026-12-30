type Ty = List<Int>;
export const main: Main = Do(function* () {
  yield* print(show(counterexample((n: Ty) => n.reverse().reverse() === n)));
  yield* print(counterexample((n: Ty) => n.reverse().reverse() === n) === none());
  return yield* print(show(counterexample((n: Ty) => n.reverse().reverse() === n)));
});
