export const main: Main = Do(function* () {
const t1 = yield* now();
yield* sleep(5);
const t2 = yield* now();
  yield* print(t2 >= t1);
  yield* print(t2 - t1 >= 4);
  return yield* print(t1 > 1700000000000);
});
