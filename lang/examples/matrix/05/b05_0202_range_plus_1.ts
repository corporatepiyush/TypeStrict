const add = (a: Between<0, 9>, b: Between<10, 20>): Between<10, 29> => a.plus(b);
const wide = (a: Between<0, 9>): Between<0, 100000> => a.within<0, 100000>();
export const main: Main = Do(function* () {
  yield* print(add(7, 11));
  yield* print(wide(7));
  yield* print(add(0, 10));
  return yield* print(show(list(wide(9), wide(0))));
});
