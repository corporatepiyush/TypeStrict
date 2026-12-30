export const main: Main = Do(function* () {
  yield* print(show(countFrom(0).take(5).toList()));
  yield* print(show(countFrom(0).map((x) => x * x).take(5).toList()));
  yield* print(show(countFrom(0).filter((x) => x % 3 === 0, 5).take(5).toList()));
  yield* print(show(countFrom(0).takeWhile((x) => x < 4).take(5).toList()));
  yield* print(show(countFrom(0).drop(3).take(5).toList()));
  yield* print(show(countFrom(0).scan(0, (t, x) => t + x).take(5).toList()));
  yield* print(show(countFrom(0).zip(stream(list("a", "b", "c"))).take(5).toList()));
  yield* print(countFrom(0).take(5).fold(0, (t, x) => t + x));
  yield* print(show(countFrom(0).take(5).find((x) => x > 2)));
  yield* print(show(countFrom(0).take(5).append(countFrom(0).take(2)).toList()));
  yield* print(show(countFrom(0).take(-1).toList()));
  return yield* print(show(countFrom(0).take(5).drop(-1).toList()));
});
