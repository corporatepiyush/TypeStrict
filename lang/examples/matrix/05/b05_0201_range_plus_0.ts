const add = (a: Between<1, 5>, b: Between<1, 5>): Between<2, 10> => a.plus(b);
const wide = (a: Between<1, 5>): Between<0, 100000> => a.within<0, 100000>();
export const main: Main = Do(function* () {
  yield* print(add(3, 1));
  yield* print(wide(3));
  yield* print(add(1, 1));
  return yield* print(show(list(wide(5), wide(1))));
});
