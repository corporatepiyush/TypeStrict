const x: number = 0.0000000001;
const y: number = 10000000000.0;
export const main: Main = Do(function* () {
  yield* print(x + y);
  yield* print(x - y);
  yield* print(x * y);
  yield* print(x / y);
  yield* print(x < y);
  yield* print(x === y);
  yield* print(`${x}|${y}`);
  return yield* print(show(list(x, y)));
});
