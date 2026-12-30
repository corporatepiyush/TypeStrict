export const main: Main = Do(function* () {
const xs = list<number>(-1.0, 0.75, -1.5, 1.75, -0.75, 0.0, -1.0, -1.25, -0.75, 1.75, -1.5, -0.75, 1.0);
  yield* print(xs.len());
  yield* print(show(xs));
  yield* print(show(xs.get(-1)));
  yield* print(show(xs.get(0)));
  yield* print(show(xs.get(6)));
  yield* print(show(xs.get(12)));
  yield* print(show(xs.get(13)));
  yield* print(show(xs.get(18)));
  yield* print(show(xs.at(0)));
  return yield* print(show(xs.at(12)));
});
