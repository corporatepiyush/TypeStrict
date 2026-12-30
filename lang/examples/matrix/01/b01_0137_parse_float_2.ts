const read = (s: string): Option<Finite> => s.parseFloat();
export const main: Main = Do(function* () {
  yield* print(show(read("abc")));
  yield* print(show(read("1.5.2")));
  yield* print(show(read("NaN")));
  return yield* print(show(read("Inf")));
});
