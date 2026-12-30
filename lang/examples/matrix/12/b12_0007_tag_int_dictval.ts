type TgInt = { tag: "full"; v: Int } | { tag: "empty" };
const keep = (v: TgInt): TgInt => v;
const all = Do(function* () {
  const a = keep({ tag: "empty" });
  const b = keep({ tag: "full", v: -1 });
  const c = keep({ tag: "empty" });
  const dv = dict<Int, TgInt>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<TgInt>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<TgInt>(), (acc, _n, v) => acc.concat(list<TgInt>(v)))));
  return yield* print(dv === dict<Int, TgInt>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
