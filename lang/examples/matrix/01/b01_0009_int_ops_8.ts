const x: Int = 123456789;
const b: Between<1, 1000> = between<1, 1000>(1000).orElse(1);
const y: Int = 1000;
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
