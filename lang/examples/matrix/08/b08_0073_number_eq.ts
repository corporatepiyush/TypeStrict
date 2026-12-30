const held_ = <T>(x: T): T => x;
const keep = (v: number): number => v;
const all = Do(function* () {
  const a = keep(1000000000000000000000.000000);
  const b = keep(9.25);
  const c = keep(0.0);
  yield* print(show(list<number>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(1000000000000000000000.000000));
  yield* print(list<number>(a, b) === list<number>(a, c));
  yield* print(some<number>(a) === some<number>(b));
  yield* print(some<number>(c) === none<number>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
