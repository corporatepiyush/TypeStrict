type TgInt = { tag: "full"; v: Int } | { tag: "empty" };
const keep = (v: TgInt): TgInt => v;
const rep = (n: Int, x: TgInt, acc: List<TgInt>): List<TgInt> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<TgInt>, d: TgInt): TgInt => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep({ tag: "full", v: 8 });
  const b = keep({ tag: "full", v: -8 });
  const c = keep({ tag: "full", v: -8 });
  yield* print(show(list<TgInt>(a, b, c)));
  yield* print(show(rep(3, a, list<TgInt>())));
  yield* print(rep(20000, b, list<TgInt>()).len());
  yield* print(show(last_(list<TgInt>(a, b, c), a)));
  yield* print(show(last_(list<TgInt>(), b)));
  yield* print(show(rep(2000, c, list<TgInt>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
