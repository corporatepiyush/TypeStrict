const keep = (v: Unit): Unit => v;
const all = Do(function* () {
  const a = keep(unit);
  const b = keep(unit);
  const c = keep(unit);
  yield* print(show(list<Unit>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Unit>(a, b, c)));
  yield* print(show(some<Unit>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
