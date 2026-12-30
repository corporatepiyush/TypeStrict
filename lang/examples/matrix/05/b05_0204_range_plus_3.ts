const add = (a: Between<0, 0>, b: Between<0, 0>): Between<0, 0> => a.plus(b);
const wide = (a: Between<0, 0>): Between<0, 100000> => a.within<0, 100000>();
export const main: Main = Do(function* () {
  yield* print(add(0, 0));
  yield* print(wide(0));
  yield* print(add(0, 0));
  return yield* print(show(list(wide(0), wide(0))));
});
