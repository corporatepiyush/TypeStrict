export const main: Main = Do(function* () {
  const start = yield* now();
  yield* sleep(20);
  const end = yield* now();
  const roll = yield* randomBelow(6);
  return yield* print(end - start >= 15, roll < 6 && roll >= 0);
});
