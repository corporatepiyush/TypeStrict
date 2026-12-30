const x: Int = 1;
const b: Between<1, 1> = between<1, 1>(1).orElse(1);
const y: Int = 1;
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
