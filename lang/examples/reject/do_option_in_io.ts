// expect: a `yield*` here takes an `Option` or a `Result` inside an `IO` block
export const main: Main = Do(function* () {
  const n = yield* some(1);
  yield* print(n.show());
  return unit;
});
