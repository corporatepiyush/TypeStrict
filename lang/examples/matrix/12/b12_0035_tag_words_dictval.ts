type Word = "zz" | "aa" | "mm";
type TgWords = { tag: "full"; v: Word } | { tag: "empty" };
const keep = (v: TgWords): TgWords => v;
const all = Do(function* () {
  const a = keep({ tag: "full", v: "mm" });
  const b = keep({ tag: "full", v: "mm" });
  const c = keep({ tag: "full", v: "mm" });
  const dv = dict<Int, TgWords>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<TgWords>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<TgWords>(), (acc, _n, v) => acc.concat(list<TgWords>(v)))));
  return yield* print(dv === dict<Int, TgWords>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
