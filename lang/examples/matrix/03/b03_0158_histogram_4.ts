export const main: Main = Do(function* () {
const xs = list<number>(10.0, 11.0, 1.375, 9.375, -5.75, 1.875, -3.875, -4.125, 10.0, 2.375, -4.375, -2.875, -4.75, 6.125, 9.875, -5.125, 0.75, -5.25, 4.125, -0.875, 9.75, 0.5, 7.125, 7.625, 3.25, 1.875, -3.625, 1.875, 4.375, 8.0);
  yield* print(show(xs.histogram(2.0, 2.5, 3)));
  yield* print(xs.len());
  return yield* print(show(list<number>().histogram(2.0, 2.5, 3)));
});
