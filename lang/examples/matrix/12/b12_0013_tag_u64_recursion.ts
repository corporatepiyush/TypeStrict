type TgU64 = { tag: "full"; v: Integer<"u64"> } | { tag: "empty" };
const keep = (v: TgU64): TgU64 => v;
const rep = (n: Int, x: TgU64, acc: List<TgU64>): List<TgU64> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<TgU64>, d: TgU64): TgU64 => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep({ tag: "full", v: 57 });
  const b = keep({ tag: "full", v: 9223372036854775808 });
  const c = keep({ tag: "full", v: 18446744073709551615 });
  yield* print(show(list<TgU64>(a, b, c)));
  yield* print(show(rep(3, a, list<TgU64>())));
  yield* print(rep(20000, b, list<TgU64>()).len());
  yield* print(show(last_(list<TgU64>(a, b, c), a)));
  yield* print(show(last_(list<TgU64>(), b)));
  yield* print(show(rep(2000, c, list<TgU64>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
