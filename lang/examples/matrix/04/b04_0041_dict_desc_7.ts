const down: Ord<Int> = { equals: intOrd.equals, compare: (a, b) => intOrd.compare(b, a) };
export const main: Main = Do(function* () {
const d = list<Int>(384, -68, 404, -305, -638, -725, -37).fold(dict<Int, Int>(down), (d, k) => d.set(k, 1));
  yield* print(show(d.keys().take(5)));
  yield* print(d.size());
  yield* print(show(d.firstKey()));
  yield* print(show(d.lastKey()));
  yield* print(show(d.floorKey(3)));
  yield* print(show(d.ceilingKey(3)));
  return yield* print(show(d.keysBetween(100, -100).take(5)));
});
