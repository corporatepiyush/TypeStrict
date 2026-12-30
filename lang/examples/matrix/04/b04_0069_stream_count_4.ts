export const main: Main = Do(function* () {
  yield* print(show(countFrom(5).take(100).toList()));
  yield* print(show(countFrom(5).map((x) => x * x).take(100).toList()));
  yield* print(show(countFrom(5).filter((x) => x % 3 === 0, 5).take(100).toList()));
  yield* print(show(countFrom(5).takeWhile((x) => x < 9).take(100).toList()));
  yield* print(show(countFrom(5).drop(3).take(100).toList()));
  yield* print(show(countFrom(5).scan(0, (t, x) => t + x).take(100).toList()));
  yield* print(show(countFrom(5).zip(stream(list("a", "b", "c"))).take(100).toList()));
  yield* print(countFrom(5).take(100).fold(0, (t, x) => t + x));
  yield* print(show(countFrom(5).take(100).find((x) => x > 7)));
  yield* print(show(countFrom(5).take(100).append(countFrom(0).take(2)).toList()));
  yield* print(show(countFrom(5).take(-1).toList()));
  return yield* print(show(countFrom(5).take(100).drop(-1).toList()));
});
