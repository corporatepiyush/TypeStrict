const read = (s: string): Option<Int> => s.parseInt();
export const main: Main = Do(function* () {
  yield* print(show(read("0")));
  yield* print(show(read("7")));
  yield* print(show(read("-7")));
  yield* print(show(read("42")));
  yield* print(read("0").map((n) => n + 1).orElse(-1));
  yield* print(read("7").map((n) => n + 1).orElse(-1));
  yield* print(read("-7").map((n) => n + 1).orElse(-1));
  return yield* print(read("42").map((n) => n + 1).orElse(-1));
});
