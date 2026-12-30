const add = (d: Dict<Int, Int>, i: Int): Dict<Int, Int> => d.set((i * 31) % 101, d.get((i * 31) % 101).orElse(0) + i);
export const main: Main = Do(function* () {
const d = range(0, 100000).fold(dict<Int, Int>(intOrd), add);
  yield* print(d.size());
  yield* print(show(d.get(0)));
  yield* print(d.fold(0, (t, k, v) => t + v));
  yield* print(d.fold(0, (t, k, _v) => t * 3 % 1000003 + k));
  yield* print(d.keys().filter((k) => k % 2 === 0).len());
  yield* print(d.keys().fold(d, (acc, k) => acc.remove(k)).size());
  return yield* print(d.size());
});
