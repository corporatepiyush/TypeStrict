const x: Int = -4611686018427387904;
const b: NonZero = -5;
const y: Int = -5;
export const main: Main = Do(function* () {
  yield* print(x / b);
  yield* print(x % b);
  yield* print(`${x} ${y}`);
  yield* print(x < y);
  yield* print(x >= y);
  yield* print(x === y);
  yield* print(x + y);
  return yield* print(x - y);
});
