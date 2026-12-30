const held_ = <T>(x: T): T => x;
type Un = { tag: "num"; n: Int } | { tag: "str"; s: string } | { tag: "nil" };
const keep = (v: Result<Int, Un>): Result<Int, Un> => v;
const all = Do(function* () {
  const a = keep(err<Un, Int>({ tag: "nil" }));
  const b = keep(ok<Int, Un>(2));
  const c = keep(err<Un, Int>({ tag: "str", s: "tab\t!" }));
  yield* print(show(list<Result<Int, Un>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(err<Un, Int>({ tag: "nil" })));
  yield* print(list<Result<Int, Un>>(a, b) === list<Result<Int, Un>>(a, c));
  yield* print(some<Result<Int, Un>>(a) === some<Result<Int, Un>>(b));
  yield* print(some<Result<Int, Un>>(c) === none<Result<Int, Un>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
