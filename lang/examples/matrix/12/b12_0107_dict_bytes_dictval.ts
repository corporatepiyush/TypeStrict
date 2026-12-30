const keep = (v: Dict<Int, Bytes>): Dict<Int, Bytes> => v;
const all = Do(function* () {
  const a = keep(dict<Int, Bytes>());
  const b = keep(dict<Int, Bytes>().set(18, utf8("a")).set(15, utf8("x y")));
  const c = keep(dict<Int, Bytes>());
  const dv = dict<Int, Dict<Int, Bytes>>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Dict<Int, Bytes>>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  return yield* print(show(dv.fold(list<Dict<Int, Bytes>>(), (acc, _n, v) => acc.concat(list<Dict<Int, Bytes>>(v)))));
});
export const main: Main = all;
