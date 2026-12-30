const held_ = <T>(x: T): T => x;
type RcU64 = { x: Integer<"u64">; k: Int };
const keep = (v: RcU64): RcU64 => v;
const all = Do(function* () {
  const a = keep({ x: 1, k: 2 });
  const b = keep({ x: 18446744073709551615, k: 0 });
  const c = keep({ x: 0, k: 2 });
  yield* print(show(list<RcU64>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep({ x: 1, k: 2 }));
  yield* print(list<RcU64>(a, b) === list<RcU64>(a, c));
  yield* print(some<RcU64>(a) === some<RcU64>(b));
  yield* print(some<RcU64>(c) === none<RcU64>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
