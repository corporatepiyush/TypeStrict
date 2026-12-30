const read = (s: string): Option<Finite> => s.parseFloat();
export const main: Main = Do(function* () {
  yield* print(show(read("0")));
  yield* print(show(read("1.5")));
  yield* print(show(read("-2.25")));
  return yield* print(show(read("3")));
});
