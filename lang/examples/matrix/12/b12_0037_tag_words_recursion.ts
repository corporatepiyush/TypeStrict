type Word = "zz" | "aa" | "mm";
type TgWords = { tag: "full"; v: Word } | { tag: "empty" };
const keep = (v: TgWords): TgWords => v;
const rep = (n: Int, x: TgWords, acc: List<TgWords>): List<TgWords> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<TgWords>, d: TgWords): TgWords => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep({ tag: "full", v: "aa" });
  const b = keep({ tag: "empty" });
  const c = keep({ tag: "empty" });
  yield* print(show(list<TgWords>(a, b, c)));
  yield* print(show(rep(3, a, list<TgWords>())));
  yield* print(rep(20000, b, list<TgWords>()).len());
  yield* print(show(last_(list<TgWords>(a, b, c), a)));
  yield* print(show(last_(list<TgWords>(), b)));
  yield* print(show(rep(2000, c, list<TgWords>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
