const keep = (v: Option<Between<0, 9>>): Option<Between<0, 9>> => v;
const all = Do(function* () {
  const a = keep(some<Between<0, 9>>(2));
  const b = keep(some<Between<0, 9>>(7));
  const c = keep(some<Between<0, 9>>(2));
  yield* print(show(list<Option<Between<0, 9>>>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Option<Between<0, 9>>>(a, b, c)));
  yield* print(show(some<Option<Between<0, 9>>>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
