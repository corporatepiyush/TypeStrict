const spend = (o: Once<string>): string => o.take();
const count = (o: Once<Int>): Int => o.take() + 1;
const pick = (b: boolean, o: Once<Int>): Int => b ? o.take() : o.take() * -1;
export const main: Main = Do(function* () {
  yield* print(spend(once("é")));
  yield* print(count(once(20)));
  yield* print(pick(true, once(20)));
  return yield* print(pick(false, once(20)));
});
