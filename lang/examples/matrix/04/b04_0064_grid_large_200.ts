export const main: Main = Do(function* () {
const a = gridOf(200, 200, (r, c) => ((r + c) % 3).toFloat());
const i = gridOf(200, 200, (r, c) => r === c ? 1.0 : 0.0);
  yield* print(i.mul(a).cells() === a.cells());
  yield* print(a.mul(i).sum());
  return yield* print(a.mul(a).sum());
});
