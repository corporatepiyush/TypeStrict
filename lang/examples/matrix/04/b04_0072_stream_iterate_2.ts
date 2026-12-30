export const main: Main = Do(function* () {
  yield* print(show(iterate(-1, (x) => x * -2).take(8).toList()));
  yield* print(show(iterate(-1, (x) => x * -2).drop(2).take(3).toList()));
  yield* print(show(iterate("", (s) => `${s}2`).take(4).toList()));
  yield* print(show(iterate(list<Int>(), (l) => l.append(-1)).take(3).toList()));
  return yield* print(show(iterate<[Int, Int]>([0, 1], ([a, b]) => [b, a + b]).map(([a, b]) => a).take(10).toList()));
});
