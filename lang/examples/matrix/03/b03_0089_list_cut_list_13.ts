export const main: Main = Do(function* () {
const xs = list<List<Int>>(list<Int>(), list<Int>(), list<Int>(), list<Int>(-7, -1), list<Int>(-1, -9), list<Int>(3), list<Int>(), list<Int>(), list<Int>(-4), list<Int>(7), list<Int>(), list<Int>(1), list<Int>());
  yield* print(show(xs.append(list(7, 7))));
  yield* print(show(xs.concat(xs)));
  yield* print(show(xs.reverse()));
  yield* print(show(xs.dropLast()));
  yield* print(show(xs.last()));
  yield* print(show(xs.take(-2)));
  yield* print(show(xs.drop(-2)));
  yield* print(show(xs.take(0)));
  yield* print(show(xs.drop(0)));
  yield* print(show(xs.take(1)));
  yield* print(show(xs.drop(1)));
  yield* print(show(xs.take(13)));
  yield* print(show(xs.drop(13)));
  yield* print(show(xs.take(16)));
  yield* print(show(xs.drop(16)));
  return yield* print(show(xs));
});
