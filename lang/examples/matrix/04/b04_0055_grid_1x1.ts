const cell = (r: Int, c: Int, cols: Int): number => ((r * cols + c) % 7 - 3).toFloat();
export const main: Main = Do(function* () {
const a = gridOf(1, 1, (r, c) => cell(r, c, 1));
const b = gridOf(1, 1, (r, c) => ((r + 2 * c) % 5).toFloat());
  yield* print(show(a.cells()));
  yield* print(show(a.transposed().cells()));
  yield* print(show(a.mul(b).cells()));
  yield* print(show(a.plus(a).cells()));
  yield* print(a.sum());
  yield* print(show(a.at(0, 0)));
  yield* print(show(a.at(0, 0)));
  yield* print(show(a.at(1, 0)));
  yield* print(show(a.at(0, 1)));
  yield* print(show(a.at(-1, 0)));
  return yield* print(a.transposed().transposed().cells() === a.cells());
});
