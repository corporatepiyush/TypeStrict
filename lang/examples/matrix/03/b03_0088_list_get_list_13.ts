export const main: Main = Do(function* () {
const xs = list<List<Int>>(list<Int>(), list<Int>(), list<Int>(), list<Int>(-7, -1), list<Int>(-1, -9), list<Int>(3), list<Int>(), list<Int>(), list<Int>(-4), list<Int>(7), list<Int>(), list<Int>(1), list<Int>());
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
