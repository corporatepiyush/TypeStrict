export const main: Main = Do(function* () {
const d = dict<Int, string>().set(2, "");
  yield* print(show(d));
  yield* print(show(d.get(2)));
  yield* print(show(d.get(99)));
  yield* print(d.size());
  yield* print(show(d.keys().map((k) => d.get(k))));
  yield* print(d === d.set(2, ""));
  yield* print(show(list(d, d)));
  yield* print(show(some(d)));
  return yield* print(show(d.set(100, "").remove(100)));
});
