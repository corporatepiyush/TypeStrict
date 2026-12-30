export const main: Main = Do(function* () {
const xs = list<number>(8.75, 3.375, -3.0, 5.875, -0.125, 1.625, 8.625, -1.5, -2.875, 2.125, 5.875, 6.0, 1.375, 5.0, 3.75, 2.125, -3.375, 7.75, -1.875, -4.25, 1.5, -3.875, -0.625, 6.125, -2.625, 1.625, 2.0, 1.25, 7.625, -5.25);
  yield* print(show(xs.histogram(0.0, 1.0, 1)));
  yield* print(xs.len());
  return yield* print(show(list<number>().histogram(0.0, 1.0, 1)));
});
