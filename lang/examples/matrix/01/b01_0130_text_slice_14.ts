const s: string = "abababababababababababababababababababababababababababababababababababababababababababababababababab";
export const main: Main = Do(function* () {
  yield* print(show(s.slice(0, 0)));
  yield* print(show(s.slice(0, 3)));
  yield* print(show(s.slice(1, 2)));
  yield* print(show(s.slice(-5, 2)));
  yield* print(show(s.slice(2, 100)));
  yield* print(show(s.slice(3, 1)));
  yield* print(show(s.slice(-3, -1)));
  yield* print(show(s.slice(5, 5)));
  yield* print(show(s.slice(0, 9223372036854775807)));
  yield* print(show(s.slice(-9223372036854775808, 9223372036854775807)));
  return yield* print(show(s.slice(7, 9)));
});
