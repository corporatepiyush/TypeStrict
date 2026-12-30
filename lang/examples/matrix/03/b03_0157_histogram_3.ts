export const main: Main = Do(function* () {
const xs = list<number>(-4.5, -0.625, 4.5, -5.0, -0.5, 2.375, 10.75, 4.25, -1.75, 6.625, 10.0, -3.125, 6.75, 2.75, 7.25, 8.375, 9.75, 9.875, 5.375, 7.75, 11.0, 9.125, -0.25, 2.25, 4.5, 10.25, 1.125, 6.5, 0.375, -4.0);
  yield* print(show(xs.histogram(0.0, 8.0, 8)));
  yield* print(xs.len());
  return yield* print(show(list<number>().histogram(0.0, 8.0, 8)));
});
