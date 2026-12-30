type R = { x: Int };
export const main: Main = Do(function* () {
const d = dict<Int, R>().set(5, { x: 8 }).set(5, { x: 9 }).set(1, { x: 5 }).set(3, { x: 2 });
  yield* print(show(d));
  yield* print(show(d.get(1)));
  yield* print(show(d.get(99)));
  yield* print(d.size());
  yield* print(show(d.keys().map((k) => d.get(k))));
  yield* print(d === d.set(1, { x: 5 }));
  yield* print(show(list(d, d)));
  yield* print(show(some(d)));
  return yield* print(show(d.set(100, { x: 5 }).remove(100)));
});
