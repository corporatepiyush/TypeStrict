const keep = (v: Result<Between<0, 9>, string>): Result<Between<0, 9>, string> => v;
const all = Do(function* () {
  const a = keep(ok<Between<0, 9>, string>(0));
  const b = keep(ok<Between<0, 9>, string>(1));
  const c = keep(ok<Between<0, 9>, string>(0));
  yield* print(show(list<Result<Between<0, 9>, string>>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Result<Between<0, 9>, string>>(a, b, c)));
  yield* print(show(some<Result<Between<0, 9>, string>>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
