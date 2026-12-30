// expect: a `yield*` here takes an `Option` or a `Result` inside an `IO` block
export const main: Main = Do(function* () {
  const x = yield* some(1);
  return yield* print(x.show());
});
