const keep = (v: Between<0, 9>): Between<0, 9> => v;
const all = Do(function* () {
  const a = keep(7);
  const b = keep(9);
  const c = keep(7);
  yield* print(show(list<Between<0, 9>>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Between<0, 9>>(a, b, c)));
  yield* print(show(some<Between<0, 9>>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
