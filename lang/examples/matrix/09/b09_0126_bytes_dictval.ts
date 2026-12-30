const keep = (v: Bytes): Bytes => v;
const all = Do(function* () {
  const a = keep(utf8("new\nline"));
  const b = keep(utf8("bee"));
  const c = keep(utf8("a"));
  const dv = dict<Int, Bytes>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Bytes>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  return yield* print(show(dv.fold(list<Bytes>(), (acc, _n, v) => acc.concat(list<Bytes>(v)))));
});
export const main: Main = all;
