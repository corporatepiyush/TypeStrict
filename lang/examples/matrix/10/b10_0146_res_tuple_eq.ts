const held_ = <T>(x: T): T => x;
const keep = (v: Result<[Int, string], string>): Result<[Int, string], string> => v;
const all = Do(function* () {
  const a = keep(err<string, [Int, string]>("B"));
  const b = keep(err<string, [Int, string]>("{}"));
  const c = keep(err<string, [Int, string]>("B"));
  yield* print(show(list<Result<[Int, string], string>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(err<string, [Int, string]>("B")));
  yield* print(list<Result<[Int, string], string>>(a, b) === list<Result<[Int, string], string>>(a, c));
  yield* print(some<Result<[Int, string], string>>(a) === some<Result<[Int, string], string>>(b));
  yield* print(some<Result<[Int, string], string>>(c) === none<Result<[Int, string], string>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
