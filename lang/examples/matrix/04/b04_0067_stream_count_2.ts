export const main: Main = Do(function* () {
  yield* print(show(countFrom(-3).take(7).toList()));
  yield* print(show(countFrom(-3).map((x) => x * x).take(7).toList()));
  yield* print(show(countFrom(-3).filter((x) => x % 3 === 0, 5).take(7).toList()));
  yield* print(show(countFrom(-3).takeWhile((x) => x < 1).take(7).toList()));
  yield* print(show(countFrom(-3).drop(3).take(7).toList()));
  yield* print(show(countFrom(-3).scan(0, (t, x) => t + x).take(7).toList()));
  yield* print(show(countFrom(-3).zip(stream(list("a", "b", "c"))).take(7).toList()));
  yield* print(countFrom(-3).take(7).fold(0, (t, x) => t + x));
  yield* print(show(countFrom(-3).take(7).find((x) => x > -1)));
  yield* print(show(countFrom(-3).take(7).append(countFrom(0).take(2)).toList()));
  yield* print(show(countFrom(-3).take(-1).toList()));
  return yield* print(show(countFrom(-3).take(7).drop(-1).toList()));
});
