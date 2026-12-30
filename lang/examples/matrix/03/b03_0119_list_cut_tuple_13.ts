export const main: Main = Do(function* () {
const xs = list<[Int, string]>([1, "x"], [3, "y"], [2, "x"], [2, "x"], [3, "y"], [2, "x"], [0, "x"], [0, "y"], [1, "x"], [1, "x"], [1, "x"], [0, "y"], [2, "y"]);
  yield* print(show(xs.append([8, "q"])));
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
