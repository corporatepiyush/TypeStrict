const add = (a: Between<5, 50>, b: Between<500, 5000>): Between<505, 5050> => a.plus(b);
const wide = (a: Between<5, 50>): Between<0, 100000> => a.within<0, 100000>();
export const main: Main = Do(function* () {
  yield* print(add(39, 3713));
  yield* print(wide(39));
  yield* print(add(5, 500));
  return yield* print(show(list(wide(50), wide(5))));
});
