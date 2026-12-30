export const main: Main = Do(function* () {
const xs = list<List<Int>>(list<Int>(5), list<Int>(-8));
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
  yield* print(show(xs.take(2)));
  yield* print(show(xs.drop(2)));
  yield* print(show(xs.take(5)));
  yield* print(show(xs.drop(5)));
  return yield* print(show(xs));
});
