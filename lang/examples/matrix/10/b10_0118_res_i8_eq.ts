const held_ = <T>(x: T): T => x;
const keep = (v: Result<Integer<"i8">, string>): Result<Integer<"i8">, string> => v;
const all = Do(function* () {
  const a = keep(ok<Integer<"i8">, string>(0));
  const b = keep(err<string, Integer<"i8">>("a"));
  const c = keep(ok<Integer<"i8">, string>(0));
  yield* print(show(list<Result<Integer<"i8">, string>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(ok<Integer<"i8">, string>(0)));
  yield* print(list<Result<Integer<"i8">, string>>(a, b) === list<Result<Integer<"i8">, string>>(a, c));
  yield* print(some<Result<Integer<"i8">, string>>(a) === some<Result<Integer<"i8">, string>>(b));
  yield* print(some<Result<Integer<"i8">, string>>(c) === none<Result<Integer<"i8">, string>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
