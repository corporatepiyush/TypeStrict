const keep = (v: Result<Int, boolean>): Result<Int, boolean> => v;
const all = Do(function* () {
  const a = keep(ok<Int, boolean>(7));
  const b = keep(ok<Int, boolean>(9));
  const c = keep(ok<Int, boolean>(7));
  yield* print(show(list<Result<Int, boolean>>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Result<Int, boolean>>(a, b, c)));
  yield* print(show(some<Result<Int, boolean>>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
