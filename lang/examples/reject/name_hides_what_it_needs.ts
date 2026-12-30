// expect: `exists` is defined from itself
export const main: Main = Do(function* () {
  const exists = yield* exists("absent").recover((_) => pure(true));
  return yield* print(exists);
});
