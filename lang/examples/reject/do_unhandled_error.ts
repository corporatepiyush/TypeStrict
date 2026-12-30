// expect: `main` must handle every error, and `"boom"` can still happen; add `.recover(...)`
const risky: IO<Int, "boom"> = fail("boom");
export const main: Main = Do(function* () {
  const n = yield* risky;
  yield* print(n.show());
  return unit;
});
