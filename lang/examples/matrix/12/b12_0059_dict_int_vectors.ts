const keep = (v: Dict<Int, Int>): Dict<Int, Int> => v;
const all = Do(function* () {
  const a = keep(dict<Int, Int>());
  const b = keep(dict<Int, Int>().set(13, -9223372036854775808).set(7, -1));
  const c = keep(dict<Int, Int>());
  const vv = vec(a, b, c);
  yield* print(show(list<Dict<Int, Int>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Dict<Int, Int>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
