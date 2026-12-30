const read = (s: string): Option<Finite> => s.parseFloat();
export const main: Main = Do(function* () {
  yield* print(show(read("100.125")));
  yield* print(show(read("1e3")));
  yield* print(show(read("2.5e-3")));
  return yield* print(show(read("")));
});
