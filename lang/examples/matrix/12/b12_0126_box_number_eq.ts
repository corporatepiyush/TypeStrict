const held_ = <T>(x: T): T => x;
type Box<T> = { v: T; n: Int };
const keep = (v: Box<number>): Box<number> => v;
const all = Do(function* () {
  const a = keep({ v: 1234567.5, n: 2 });
  const b = keep({ v: 1234567.5, n: 0 });
  const c = keep({ v: 1234567.5, n: 2 });
  yield* print(show(list<Box<number>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep({ v: 1234567.5, n: 2 }));
  yield* print(list<Box<number>>(a, b) === list<Box<number>>(a, c));
  yield* print(some<Box<number>>(a) === some<Box<number>>(b));
  yield* print(some<Box<number>>(c) === none<Box<number>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
