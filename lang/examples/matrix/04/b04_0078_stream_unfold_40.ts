const step = (s: Int): Option<{ item: Int; next: Int }> => s > 0 ? some({ item: s * s, next: s - 1 }) : none();
export const main: Main = Do(function* () {
  yield* print(show(unfold(40, step).take(100).toList()));
  yield* print(show(unfold(40, step).take(3).toList()));
  return yield* print(unfold(40, step).take(100).fold(0, (a, b) => a + b));
});
