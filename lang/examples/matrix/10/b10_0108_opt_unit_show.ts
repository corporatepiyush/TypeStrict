const keep = (v: Option<Unit>): Option<Unit> => v;
const all = Do(function* () {
  const a = keep(some<Unit>(unit));
  const b = keep(some<Unit>(unit));
  const c = keep(some<Unit>(unit));
  yield* print(show(list<Option<Unit>>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Option<Unit>>(a, b, c)));
  yield* print(show(some<Option<Unit>>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
