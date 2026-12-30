const x: number = 123.456;
const y: number = 7.0;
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
