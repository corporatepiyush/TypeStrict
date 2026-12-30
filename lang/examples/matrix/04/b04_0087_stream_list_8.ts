export const main: Main = Do(function* () {
const xs = list<Int>(0, 3, -2, 2, 0, -6, -4, 3);
  yield* print(show(stream(xs).toList()));
  yield* print(show(stream(xs).filter((x) => x > 1).map((x) => x * 2).toList()));
  yield* print(show(stream(xs).scan(100, (t, x) => t - x).toList()));
  yield* print(show(stream(xs).zip(stream(xs).drop(1)).map((q) => q.second - q.first).toList()));
  yield* print(show(stream(xs).take(3).append(stream(xs).drop(3)).toList()));
  yield* print(show(stream(xs).find((x) => x < 0)));
  yield* print(show(stream(xs).takeWhile((x) => x !== 1).toList()));
  return yield* print(stream(xs).fold(0, (t, x) => t * 2 + x));
});
