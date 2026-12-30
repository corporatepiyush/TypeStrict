export const main: Main = Do(function* () {
const xs = list<List<Int>>(list<Int>(1, -2));
  yield* print(xs.len());
  yield* print(show(xs));
  yield* print(show(xs.get(-1)));
  yield* print(show(xs.get(0)));
  yield* print(show(xs.get(0)));
  yield* print(show(xs.get(0)));
  yield* print(show(xs.get(1)));
  yield* print(show(xs.get(6)));
  yield* print(show(xs.at(0)));
  return yield* print(show(xs.at(0)));
});
