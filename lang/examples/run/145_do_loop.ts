// Recursion through `return yield` is compiled to a loop: two million steps, no stack.
const sum = (n: Int, total: Int): IO<Int, never, "task"> => n <= 0 ? pure(total) : Do(function* () {
  const next = total + n;
  yield* atomically(done(unit));
  return yield* sum(n - 1, next);
});
export const main: Main = Do(function* () {
  const total = yield* sum(2000000, 0);
  yield* print(total.show());
  return unit;
});
