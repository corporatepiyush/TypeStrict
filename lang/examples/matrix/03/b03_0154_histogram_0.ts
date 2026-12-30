export const main: Main = Do(function* () {
const xs = list<number>(3.625, 4.875, 7.5, 9.75, -0.25, 3.25, 1.0, -0.875, 4.5, -5.5, -3.375, 0.625, 4.375, 0.75, 1.625, -1.125, 3.0, 9.5, 4.375, 7.25, 8.75, 0.625, 5.125, 5.875, -2.5, -5.75, 2.375, 2.5, -3.625, 6.0);
  yield* print(show(xs.histogram(0.0, 10.0, 5)));
  yield* print(xs.len());
  return yield* print(show(list<number>().histogram(0.0, 10.0, 5)));
});
