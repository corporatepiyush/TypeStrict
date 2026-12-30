export const main: Main = Do(function* () {
const xs = yield* forEach(range(0, 100), (_) => randomBelow(2));
const ys = yield* randomBytes(16).map((b) => b.length());
  yield* print(xs.all((x) => x >= 0 && x < 2));
  yield* print(xs.len());
  return yield* print(ys);
});
