type RcI8 = { x: Integer<"i8">; k: Int };
const keep = (v: RcI8): RcI8 => v;
const rep = (n: Int, x: RcI8, acc: List<RcI8>): List<RcI8> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<RcI8>, d: RcI8): RcI8 => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep({ x: 0, k: 3 });
  const b = keep({ x: 1, k: 3 });
  const c = keep({ x: 0, k: 3 });
  yield* print(show(list<RcI8>(a, b, c)));
  yield* print(show(rep(3, a, list<RcI8>())));
  yield* print(rep(20000, b, list<RcI8>()).len());
  yield* print(show(last_(list<RcI8>(a, b, c), a)));
  yield* print(show(last_(list<RcI8>(), b)));
  yield* print(show(rep(2000, c, list<RcI8>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
