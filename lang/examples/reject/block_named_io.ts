// expect: `function` exists only as a block
export const main: Main = io(function* () {
  return yield* print("x");
});
