const add = (a: Between<100, 999>, b: Between<1, 1>): Between<101, 1000> => a.plus(b);
const wide = (a: Between<100, 999>): Between<0, 100000> => a.within<0, 100000>();
export const main: Main = Do(function* () {
  yield* print(add(567, 1));
  yield* print(wide(567));
  yield* print(add(100, 1));
  return yield* print(show(list(wide(999), wide(100))));
});
