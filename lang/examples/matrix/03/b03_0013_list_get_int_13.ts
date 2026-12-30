export const main: Main = Do(function* () {
const xs = list<Int>(22, 16, 0, -30, 2, 10, 24, -39, -18, 17, 19, 48, 37);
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
