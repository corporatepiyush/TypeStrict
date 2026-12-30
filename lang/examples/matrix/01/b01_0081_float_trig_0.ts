const x: number = 0.1;
export const main: Main = Do(function* () {
  yield* print(x.sin().toFixed(6));
  yield* print(x.cos().toFixed(6));
  yield* print(x.tan().toFixed(6));
  yield* print(x.atan().toFixed(6));
  yield* print(x.exp().toFixed(6));
  yield* print(x.log().toFixed(6));
  yield* print(x.asin().toFixed(6));
  yield* print(x.acos().toFixed(6));
  yield* print(x.pow(3.0).toFixed(4));
  return yield* print(x.atan2(2.0).toFixed(6));
});
