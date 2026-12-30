const held_ = <T>(x: T): T => x;
type RcByte = { x: Byte; k: Int };
const keep = (v: RcByte): RcByte => v;
const all = Do(function* () {
  const a = keep({ x: 1, k: 1 });
  const b = keep({ x: 1, k: 2 });
  const c = keep({ x: 238, k: 1 });
  yield* print(show(list<RcByte>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep({ x: 1, k: 1 }));
  yield* print(list<RcByte>(a, b) === list<RcByte>(a, c));
  yield* print(some<RcByte>(a) === some<RcByte>(b));
  yield* print(some<RcByte>(c) === none<RcByte>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
