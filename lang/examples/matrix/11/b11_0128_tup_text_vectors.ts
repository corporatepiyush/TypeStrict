const keep = (v: [string, Int]): [string, Int] => v;
const all = Do(function* () {
  const a = keep(["10", 2]);
  const b = keep(["9", 2]);
  const c = keep(["tab\t!", 2]);
  const vv = vec(a, b, c);
  yield* print(show(list<[string, Int]>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<[string, Int]>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
