const x: Int = 0;
const b: Between<1, 5> = between<1, 5>(5).orElse(1);
const y: Int = 5;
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
