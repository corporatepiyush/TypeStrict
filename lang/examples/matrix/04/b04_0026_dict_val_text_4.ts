export const main: Main = Do(function* () {
const d = dict<Int, string>().set(3, "v").set(4, "é").set(0, "é").set(1, "v");
  yield* print(show(d));
  yield* print(show(d.get(0)));
  yield* print(show(d.get(99)));
  yield* print(d.size());
  yield* print(show(d.keys().map((k) => d.get(k))));
  yield* print(d === d.set(0, "é"));
  yield* print(show(list(d, d)));
  yield* print(show(some(d)));
  return yield* print(show(d.set(100, "é").remove(100)));
});
