type Box<T> = { v: T; n: Int };
const keep = (v: Box<Box<Bytes>>): Box<Box<Bytes>> => v;
const all = Do(function* () {
  const a = keep({ v: { v: utf8("new\nline"), n: 0 }, n: 2 });
  const b = keep({ v: { v: utf8("q\"uote"), n: 1 }, n: 3 });
  const c = keep({ v: { v: utf8("a"), n: 0 }, n: 2 });
  const dv = dict<Int, Box<Box<Bytes>>>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Box<Box<Bytes>>>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  return yield* print(show(dv.fold(list<Box<Box<Bytes>>>(), (acc, _n, v) => acc.concat(list<Box<Box<Bytes>>>(v)))));
});
export const main: Main = all;
