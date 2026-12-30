type TgBytes = { tag: "full"; v: Bytes } | { tag: "empty" };
const keep = (v: TgBytes): TgBytes => v;
const rep = (n: Int, x: TgBytes, acc: List<TgBytes>): List<TgBytes> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<TgBytes>, d: TgBytes): TgBytes => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep({ tag: "full", v: utf8("<a&b>") });
  const b = keep({ tag: "full", v: utf8("") });
  const c = keep({ tag: "full", v: utf8("<a&b>") });
  yield* print(show(list<TgBytes>(a, b, c)));
  yield* print(show(rep(3, a, list<TgBytes>())));
  yield* print(rep(20000, b, list<TgBytes>()).len());
  yield* print(show(last_(list<TgBytes>(a, b, c), a)));
  yield* print(show(last_(list<TgBytes>(), b)));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
