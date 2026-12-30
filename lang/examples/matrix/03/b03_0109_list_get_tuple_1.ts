export const main: Main = Do(function* () {
const xs = list<[Int, string]>([1, "x"]);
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
