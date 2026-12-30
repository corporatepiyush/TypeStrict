const held_ = <T>(x: T): T => x;
const keep = (v: Unit): Unit => v;
const all = Do(function* () {
  const a = keep(unit);
  const b = keep(unit);
  const c = keep(unit);
  yield* print(show(list<Unit>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(unit));
  yield* print(list<Unit>(a, b) === list<Unit>(a, c));
  yield* print(some<Unit>(a) === some<Unit>(b));
  yield* print(some<Unit>(c) === none<Unit>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
