type Flat = { n: Int; s: string };
const keep = (v: Result<Int, Flat>): Result<Int, Flat> => v;
const all = Do(function* () {
  const a = keep(err<Flat, Int>({ n: -3, s: "é😀" }));
  const b = keep(ok<Int, Flat>(0));
  const c = keep(ok<Int, Flat>(3));
  const vv = vec(a, b, c);
  yield* print(show(list<Result<Int, Flat>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Result<Int, Flat>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
