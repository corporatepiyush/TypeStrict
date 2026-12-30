export const main: Main = Do(function* () {
const d = dict<Int, number>().set(1, 2.0);
  yield* print(show(d));
  yield* print(show(d.get(1)));
  yield* print(show(d.get(99)));
  yield* print(d.size());
  yield* print(show(d.keys().map((k) => d.get(k))));
  yield* print(d === d.set(1, 2.0));
  yield* print(show(list(d, d)));
  yield* print(show(some(d)));
  return yield* print(show(d.set(100, 2.0).remove(100)));
});
