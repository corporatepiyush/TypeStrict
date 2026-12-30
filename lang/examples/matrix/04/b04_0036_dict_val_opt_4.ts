export const main: Main = Do(function* () {
const d = dict<Int, Option<string>>().set(3, some("q")).set(3, none()).set(0, some("q")).set(2, some("q"));
  yield* print(show(d));
  yield* print(show(d.get(0)));
  yield* print(show(d.get(99)));
  yield* print(d.size());
  yield* print(show(d.keys().map((k) => d.get(k))));
  yield* print(d === d.set(0, some("q")));
  yield* print(show(list(d, d)));
  yield* print(show(some(d)));
  return yield* print(show(d.set(100, some("q")).remove(100)));
});
