const x: Int32 = -2147483648;
const y: Int32 = -1;
export const main: Main = Do(function* () {
  yield* print(show(x.addChecked(y)));
  yield* print(show(x.subChecked(y)));
  yield* print(show(x.mulChecked(y)));
  yield* print(x.addWrapping(y));
  yield* print(x.subWrapping(y));
  yield* print(x.mulWrapping(y));
  yield* print(x - y);
  yield* print(x.min(y));
  yield* print(x.max(y));
  yield* print(x < y);
  yield* print(x === y);
  yield* print(x >= y);
  yield* print(show(list(x, y, x).sorted()));
  return yield* print(show(list(x, y).unique()));
});
