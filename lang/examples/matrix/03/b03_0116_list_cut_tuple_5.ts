export const main: Main = Do(function* () {
const xs = list<[Int, string]>([0, "y"], [2, "y"], [2, "x"], [0, "x"], [2, "y"]);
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
  yield* print(show(xs.take(5)));
  yield* print(show(xs.drop(5)));
  yield* print(show(xs.take(8)));
  yield* print(show(xs.drop(8)));
  return yield* print(show(xs));
});
