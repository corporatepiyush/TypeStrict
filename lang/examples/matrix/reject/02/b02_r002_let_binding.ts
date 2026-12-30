// expect: only `const` exists
export const main: Main = Do(function* () {
  let x = 1;
  return yield* print(x);
});
