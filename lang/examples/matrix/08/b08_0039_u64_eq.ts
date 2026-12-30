const held_ = <T>(x: T): T => x;
const keep = (v: Integer<"u64">): Integer<"u64"> => v;
const all = Do(function* () {
  const a = keep(1);
  const b = keep(18446744073709551615);
  const c = keep(1);
  yield* print(show(list<Integer<"u64">>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(1));
  yield* print(list<Integer<"u64">>(a, b) === list<Integer<"u64">>(a, c));
  yield* print(some<Integer<"u64">>(a) === some<Integer<"u64">>(b));
  yield* print(some<Integer<"u64">>(c) === none<Integer<"u64">>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
