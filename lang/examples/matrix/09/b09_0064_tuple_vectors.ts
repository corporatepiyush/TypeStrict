const keep = (v: [Int, string]): [Int, string] => v;
const all = Do(function* () {
  const a = keep([2, "B"]);
  const b = keep([1, "q\"uote"]);
  const c = keep([2, "B"]);
  const vv = vec(a, b, c);
  yield* print(show(list<[Int, string]>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<[Int, string]>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
