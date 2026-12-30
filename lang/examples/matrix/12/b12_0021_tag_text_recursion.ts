type TgText = { tag: "full"; v: string } | { tag: "empty" };
const keep = (v: TgText): TgText => v;
const rep = (n: Int, x: TgText, acc: List<TgText>): List<TgText> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<TgText>, d: TgText): TgText => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep({ tag: "full", v: "B" });
  const b = keep({ tag: "empty" });
  const c = keep({ tag: "full", v: "B" });
  yield* print(show(list<TgText>(a, b, c)));
  yield* print(show(rep(3, a, list<TgText>())));
  yield* print(rep(20000, b, list<TgText>()).len());
  yield* print(show(last_(list<TgText>(a, b, c), a)));
  yield* print(show(last_(list<TgText>(), b)));
  yield* print(show(rep(2000, c, list<TgText>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
