type TgByte = { tag: "full"; v: Byte } | { tag: "empty" };
const keep = (v: TgByte): TgByte => v;
const rep = (n: Int, x: TgByte, acc: List<TgByte>): List<TgByte> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<TgByte>, d: TgByte): TgByte => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep({ tag: "empty" });
  const b = keep({ tag: "full", v: 128 });
  const c = keep({ tag: "full", v: 128 });
  yield* print(show(list<TgByte>(a, b, c)));
  yield* print(show(rep(3, a, list<TgByte>())));
  yield* print(rep(20000, b, list<TgByte>()).len());
  yield* print(show(last_(list<TgByte>(a, b, c), a)));
  yield* print(show(last_(list<TgByte>(), b)));
  yield* print(show(rep(2000, c, list<TgByte>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
