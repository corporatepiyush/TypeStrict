// expect: a do-block ends with `return`
export const main: Main = Do(function* () {
  yield* print(1);
});
