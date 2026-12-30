type Point = [Int, Int];
const where = (p: Point): string => match(p)
  .case([0, 0], (_) => "origin").case([0, anything], (_) => "y-axis").case([anything, 0], (_) => "x-axis")
  .when([anything, anything], ([a, b]) => a === b, (_) => "diag").else(([a, b]) => `off ${a + b}`);
export const main: Main = Do(function* () {
  yield* print(where([2, 3]));
  yield* print(where([3, 2]));
  return yield* print(where([2, 2]));
});
