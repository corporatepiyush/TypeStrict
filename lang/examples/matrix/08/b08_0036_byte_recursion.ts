const keep = (v: Byte): Byte => v;
const rep = (n: Int, x: Byte, acc: List<Byte>): List<Byte> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Byte>, d: Byte): Byte => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(4);
  const b = keep(127);
  const c = keep(4);
  yield* print(show(list<Byte>(a, b, c)));
  yield* print(show(rep(3, a, list<Byte>())));
  yield* print(rep(20000, b, list<Byte>()).len());
  yield* print(show(last_(list<Byte>(a, b, c), a)));
  yield* print(show(last_(list<Byte>(), b)));
  yield* print(show(rep(2000, c, list<Byte>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
