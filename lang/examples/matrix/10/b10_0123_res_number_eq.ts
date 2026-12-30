const held_ = <T>(x: T): T => x;
const keep = (v: Result<number, string>): Result<number, string> => v;
const all = Do(function* () {
  const a = keep(ok<number, string>(3.75));
  const b = keep(ok<number, string>(1000000000000000000000.000000));
  const c = keep(ok<number, string>(-2.5));
  yield* print(show(list<Result<number, string>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(ok<number, string>(3.75)));
  yield* print(list<Result<number, string>>(a, b) === list<Result<number, string>>(a, c));
  yield* print(some<Result<number, string>>(a) === some<Result<number, string>>(b));
  yield* print(some<Result<number, string>>(c) === none<Result<number, string>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
