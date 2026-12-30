export const main: Main = Do(function* () {
const d = dict<Int, Dict<Int, string>>().set(5, dict<Int, string>().set(1, "a")).set(3, dict<Int, string>().set(1, "a")).set(5, dict<Int, string>().set(1, "a")).set(5, dict<Int, string>().set(1, "a"));
  yield* print(show(d));
  yield* print(show(d.get(3)));
  yield* print(show(d.get(99)));
  yield* print(d.size());
  yield* print(show(d.keys().map((k) => d.get(k))));
  yield* print(d === d.set(3, dict<Int, string>().set(1, "a")));
  yield* print(show(list(d, d)));
  yield* print(show(some(d)));
  return yield* print(show(d.set(100, dict<Int, string>().set(1, "a")).remove(100)));
});
