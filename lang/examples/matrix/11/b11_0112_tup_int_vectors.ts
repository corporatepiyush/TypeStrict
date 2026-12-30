const keep = (v: [Int, Int]): [Int, Int] => v;
const all = Do(function* () {
  const a = keep([-1, 1]);
  const b = keep([3, 2]);
  const c = keep([1, 3]);
  const vv = vec(a, b, c);
  yield* print(show(list<[Int, Int]>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<[Int, Int]>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
