const held_ = <T>(x: T): T => x;
const keep = (v: Result<Unit, string>): Result<Unit, string> => v;
const all = Do(function* () {
  const a = keep(ok<Unit, string>(unit));
  const b = keep(ok<Unit, string>(unit));
  const c = keep(ok<Unit, string>(unit));
  yield* print(show(list<Result<Unit, string>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(ok<Unit, string>(unit)));
  yield* print(list<Result<Unit, string>>(a, b) === list<Result<Unit, string>>(a, c));
  yield* print(some<Result<Unit, string>>(a) === some<Result<Unit, string>>(b));
  yield* print(some<Result<Unit, string>>(c) === none<Result<Unit, string>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
