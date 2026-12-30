const x: Int = 4611686018427387904;
const b: Between<1, 3> = between<1, 3>(3).orElse(1);
const y: Int = 3;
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
