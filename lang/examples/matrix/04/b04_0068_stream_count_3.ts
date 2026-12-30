export const main: Main = Do(function* () {
  yield* print(show(countFrom(10).take(1).toList()));
  yield* print(show(countFrom(10).map((x) => x * x).take(1).toList()));
  yield* print(show(countFrom(10).filter((x) => x % 3 === 0, 5).take(1).toList()));
  yield* print(show(countFrom(10).takeWhile((x) => x < 14).take(1).toList()));
  yield* print(show(countFrom(10).drop(3).take(1).toList()));
  yield* print(show(countFrom(10).scan(0, (t, x) => t + x).take(1).toList()));
  yield* print(show(countFrom(10).zip(stream(list("a", "b", "c"))).take(1).toList()));
  yield* print(countFrom(10).take(1).fold(0, (t, x) => t + x));
  yield* print(show(countFrom(10).take(1).find((x) => x > 12)));
  yield* print(show(countFrom(10).take(1).append(countFrom(0).take(2)).toList()));
  yield* print(show(countFrom(10).take(-1).toList()));
  return yield* print(show(countFrom(10).take(1).drop(-1).toList()));
});
