// expect: the value of this step (`Int`) is dropped
export const main: Main = Do(function* () {
yield* pure(5);
return unit;
});
