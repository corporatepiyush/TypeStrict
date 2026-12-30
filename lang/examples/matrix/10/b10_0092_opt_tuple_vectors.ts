const keep = (v: Option<[Int, string]>): Option<[Int, string]> => v;
const all = Do(function* () {
  const a = keep(none<[Int, string]>());
  const b = keep(some<[Int, string]>([-1, "x y"]));
  const c = keep(some<[Int, string]>([-3, "9"]));
  const vv = vec(a, b, c);
  yield* print(show(list<Option<[Int, string]>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Option<[Int, string]>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
