const x: Int = -7;
const b: NonZero = -2;
const y: Int = -2;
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
