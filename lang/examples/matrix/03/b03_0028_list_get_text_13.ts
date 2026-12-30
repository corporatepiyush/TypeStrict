export const main: Main = Do(function* () {
const xs = list<string>("z z", "é😀", "bb", "", "a", "a", "bb", "a", "a", "a", "z z", "bb", "");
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
