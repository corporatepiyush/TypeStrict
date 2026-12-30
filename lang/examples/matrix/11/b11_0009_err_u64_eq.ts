const held_ = <T>(x: T): T => x;
const keep = (v: Result<Int, Integer<"u64">>): Result<Int, Integer<"u64">> => v;
const all = Do(function* () {
  const a = keep(err<Integer<"u64">, Int>(0));
  const b = keep(err<Integer<"u64">, Int>(9223372036854775808));
  const c = keep(err<Integer<"u64">, Int>(9223372036854775808));
  yield* print(show(list<Result<Int, Integer<"u64">>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(err<Integer<"u64">, Int>(0)));
  yield* print(list<Result<Int, Integer<"u64">>>(a, b) === list<Result<Int, Integer<"u64">>>(a, c));
  yield* print(some<Result<Int, Integer<"u64">>>(a) === some<Result<Int, Integer<"u64">>>(b));
  yield* print(some<Result<Int, Integer<"u64">>>(c) === none<Result<Int, Integer<"u64">>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
