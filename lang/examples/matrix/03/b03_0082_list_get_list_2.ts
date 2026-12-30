export const main: Main = Do(function* () {
const xs = list<List<Int>>(list<Int>(5), list<Int>(-8));
  yield* print(xs.len());
  yield* print(show(xs));
  yield* print(show(xs.get(-1)));
  yield* print(show(xs.get(0)));
  yield* print(show(xs.get(1)));
  yield* print(show(xs.get(1)));
  yield* print(show(xs.get(2)));
  yield* print(show(xs.get(7)));
  yield* print(show(xs.at(0)));
  return yield* print(show(xs.at(1)));
});
