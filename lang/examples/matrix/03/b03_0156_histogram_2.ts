export const main: Main = Do(function* () {
const xs = list<number>(-1.125, -0.125, -2.375, 0.75, -0.625, 7.375, 0.875, 0.625, -2.875, 1.0, 6.25, 6.75, -2.875, 4.0, -0.25, -2.875, 5.5, -5.75, 4.875, 2.25, -0.125, 7.0, 11.0, -4.875, 9.125, -2.0, -5.25, -1.875, 7.125, 5.5);
  yield* print(show(xs.histogram(-5.0, 5.0, 2)));
  yield* print(xs.len());
  return yield* print(show(list<number>().histogram(-5.0, 5.0, 2)));
});
