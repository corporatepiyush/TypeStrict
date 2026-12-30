type R = { x: Int };
export const main: Main = Do(function* () {
const d = dict<Int, R>().set(5, { x: 7 });
  yield* print(show(d));
  yield* print(show(d.get(5)));
  yield* print(show(d.get(99)));
  yield* print(d.size());
  yield* print(show(d.keys().map((k) => d.get(k))));
  yield* print(d === d.set(5, { x: 7 }));
  yield* print(show(list(d, d)));
  yield* print(show(some(d)));
  return yield* print(show(d.set(100, { x: 7 }).remove(100)));
});
