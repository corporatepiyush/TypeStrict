const held_ = <T>(x: T): T => x;
const keep = (v: Between<0, 9>): Between<0, 9> => v;
const all = Do(function* () {
  const a = keep(7);
  const b = keep(5);
  const c = keep(7);
  yield* print(show(list<Between<0, 9>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(7));
  yield* print(list<Between<0, 9>>(a, b) === list<Between<0, 9>>(a, c));
  yield* print(some<Between<0, 9>>(a) === some<Between<0, 9>>(b));
  yield* print(some<Between<0, 9>>(c) === none<Between<0, 9>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
