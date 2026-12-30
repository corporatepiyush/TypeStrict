const read = (s: string): Option<Int> => s.parseInt();
export const main: Main = Do(function* () {
  yield* print(show(read("3 ")));
  yield* print(show(read("--1")));
  yield* print(show(read("1e3")));
  yield* print(show(read("12a")));
  yield* print(read("3 ").map((n) => n + 1).orElse(-1));
  yield* print(read("--1").map((n) => n + 1).orElse(-1));
  yield* print(read("1e3").map((n) => n + 1).orElse(-1));
  return yield* print(read("12a").map((n) => n + 1).orElse(-1));
});
