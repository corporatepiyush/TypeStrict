const x: number = 0.1;
const y: number = 0.2;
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
