const held_ = <T>(x: T): T => x;
const keep = (v: Result<Int, Integer<"i8">>): Result<Int, Integer<"i8">> => v;
const all = Do(function* () {
  const a = keep(err<Integer<"i8">, Int>(127));
  const b = keep(ok<Int, Integer<"i8">>(4));
  const c = keep(ok<Int, Integer<"i8">>(6));
  yield* print(show(list<Result<Int, Integer<"i8">>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(err<Integer<"i8">, Int>(127)));
  yield* print(list<Result<Int, Integer<"i8">>>(a, b) === list<Result<Int, Integer<"i8">>>(a, c));
  yield* print(some<Result<Int, Integer<"i8">>>(a) === some<Result<Int, Integer<"i8">>>(b));
  yield* print(some<Result<Int, Integer<"i8">>>(c) === none<Result<Int, Integer<"i8">>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
