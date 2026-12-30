const double = (x: Int): Int => x * 2;
const odd = (x: Int): boolean => x % 2 !== 0;
export const main: Main = Do(function* () {
  yield* print(range(0, 100000).map(double).filter(odd).len());
  yield* print(range(0, 100000).filter(odd).map(double).sum());
  yield* print(range(0, 100000).map(double).map(double).fold(0, (a, b) => (a + b) % 1000003));
  yield* print(show(range(0, 20).map(double).filter(odd).map(double)));
  yield* print(range(0, 50).flatMap((i) => range(0, i)).len());
  return yield* print(range(0, 50).flatMap((i) => range(0, i)).filter(odd).sum());
});
