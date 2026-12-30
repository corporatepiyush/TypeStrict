const held_ = <T>(x: T): T => x;
const keep = (v: Dict<Int, Unit>): Dict<Int, Unit> => v;
const all = Do(function* () {
  const a = keep(dict<Int, Unit>().set(15, unit).set(-2, unit));
  const b = keep(dict<Int, Unit>().set(18, unit).set(16, unit));
  const c = keep(dict<Int, Unit>().set(15, unit).set(-2, unit));
  yield* print(show(list<Dict<Int, Unit>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(dict<Int, Unit>().set(15, unit).set(-2, unit)));
  yield* print(list<Dict<Int, Unit>>(a, b) === list<Dict<Int, Unit>>(a, c));
  yield* print(some<Dict<Int, Unit>>(a) === some<Dict<Int, Unit>>(b));
  yield* print(some<Dict<Int, Unit>>(c) === none<Dict<Int, Unit>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
