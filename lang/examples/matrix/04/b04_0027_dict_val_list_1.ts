export const main: Main = Do(function* () {
const d = dict<Int, List<Int>>().set(0, list<Int>(2, 4));
  yield* print(show(d));
  yield* print(show(d.get(0)));
  yield* print(show(d.get(99)));
  yield* print(d.size());
  yield* print(show(d.keys().map((k) => d.get(k))));
  yield* print(d === d.set(0, list<Int>(2, 4)));
  yield* print(show(list(d, d)));
  yield* print(show(some(d)));
  return yield* print(show(d.set(100, list<Int>(2, 4)).remove(100)));
});
