const held_ = <T>(x: T): T => x;
type IntOrText = Int | string;
const keep = (v: Result<Int, IntOrText>): Result<Int, IntOrText> => v;
const all = Do(function* () {
  const a = keep(ok<Int, IntOrText>(3));
  const b = keep(err<IntOrText, Int>("tab\t!"));
  const c = keep(ok<Int, IntOrText>(3));
  yield* print(show(list<Result<Int, IntOrText>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(ok<Int, IntOrText>(3)));
  yield* print(list<Result<Int, IntOrText>>(a, b) === list<Result<Int, IntOrText>>(a, c));
  yield* print(some<Result<Int, IntOrText>>(a) === some<Result<Int, IntOrText>>(b));
  yield* print(some<Result<Int, IntOrText>>(c) === none<Result<Int, IntOrText>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
