export const main: Main = Do(function* () {
const xs = list<number>(6.375, 3.125, -0.125, 6.125, -4.25, 9.0, 10.875, 10.125, 5.375, 2.25, 1.0, 8.625, -2.875, -0.625, 7.5, 1.625, 6.375, -4.125, 0.75, -3.125, 0.375, 5.75, -3.125, 4.625, 2.25, -3.25, 4.875, 4.75, -4.75, 4.625);
  yield* print(show(xs.histogram(-1.0, 11.0, 7)));
  yield* print(xs.len());
  return yield* print(show(list<number>().histogram(-1.0, 11.0, 7)));
});
