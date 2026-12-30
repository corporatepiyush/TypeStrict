export const main: Main = Do(function* () {
const xs = list<[Int, string]>([1, "x"], [3, "y"], [2, "x"], [2, "x"], [3, "y"], [2, "x"], [0, "x"], [0, "y"], [1, "x"], [1, "x"], [1, "x"], [0, "y"], [2, "y"]);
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
