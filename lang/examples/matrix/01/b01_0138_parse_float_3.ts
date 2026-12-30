const read = (s: string): Option<Finite> => s.parseFloat();
export const main: Main = Do(function* () {
  yield* print(show(read("-inf")));
  yield* print(show(read("1e400")));
  yield* print(show(read(" 1.0")));
  return yield* print(show(read("1.0x")));
});
