export const main: Main = Do(function* () {
const xs = list<Int>(7, 1, -4, 9, 5, -5, -9, 7, -2);
  yield* print(show(stream(xs).toList()));
  yield* print(show(stream(xs).filter((x) => x > -3).map((x) => x * 2).toList()));
  yield* print(show(stream(xs).scan(100, (t, x) => t - x).toList()));
  yield* print(show(stream(xs).zip(stream(xs).drop(1)).map((q) => q.second - q.first).toList()));
  yield* print(show(stream(xs).take(3).append(stream(xs).drop(3)).toList()));
  yield* print(show(stream(xs).find((x) => x < 0)));
  yield* print(show(stream(xs).takeWhile((x) => x !== -3).toList()));
  return yield* print(stream(xs).fold(0, (t, x) => t * 2 + x));
});
