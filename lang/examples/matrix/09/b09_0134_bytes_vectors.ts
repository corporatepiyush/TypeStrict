const keep = (v: Bytes): Bytes => v;
const all = Do(function* () {
  const a = keep(utf8("back\\slash"));
  const b = keep(utf8("q\"uote"));
  const c = keep(utf8("back\\slash"));
  const vv = vec(a, b, c);
  yield* print(show(list<Bytes>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Bytes>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
