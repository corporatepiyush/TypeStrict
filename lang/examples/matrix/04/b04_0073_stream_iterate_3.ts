export const main: Main = Do(function* () {
  yield* print(show(iterate(7, (x) => x * 1).take(4).toList()));
  yield* print(show(iterate(7, (x) => x * 1).drop(2).take(3).toList()));
  yield* print(show(iterate("", (s) => `${s}3`).take(4).toList()));
  yield* print(show(iterate(list<Int>(), (l) => l.append(7)).take(3).toList()));
  return yield* print(show(iterate<[Int, Int]>([0, 1], ([a, b]) => [b, a + b]).map(([a, b]) => a).take(10).toList()));
});
