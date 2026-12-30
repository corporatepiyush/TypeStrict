const keep = (v: List<Bytes>): List<Bytes> => v;
const all = Do(function* () {
  const a = keep(list<Bytes>(utf8("bee")));
  const b = keep(list<Bytes>(utf8("日本"), utf8("new\nline")));
  const c = keep(list<Bytes>(utf8("a"), utf8("<a&b>"), utf8("{}")));
  const vv = vec(a, b, c);
  yield* print(show(list<List<Bytes>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<List<Bytes>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
