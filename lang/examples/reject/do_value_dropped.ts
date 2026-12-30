// expect: the value of this step (`Int`) is dropped; use it under a name
export const main: Main = Do(function* () {
  yield* pure(1);
  return unit;
});
