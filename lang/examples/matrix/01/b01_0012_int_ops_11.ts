const x: Int = 999999937;
const b: NonZero = -13;
const y: Int = -13;
export const main: Main = Do(function* () {
  yield* print(x / b);
  yield* print(x % b);
  yield* print(`${x} ${y}`);
  yield* print(x < y);
  yield* print(x >= y);
  yield* print(x === y);
  yield* print(x + y);
  yield* print(x - y);
  return yield* print(x * y);
});
