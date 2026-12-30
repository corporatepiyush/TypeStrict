// expect: a step is written `yield* e`, with the star
export const main: Main = Do(function* () {
  yield print("a");
  return unit;
});
