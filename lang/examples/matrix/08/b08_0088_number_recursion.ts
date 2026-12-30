const keep = (v: number): number => v;
const rep = (n: Int, x: number, acc: List<number>): List<number> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<number>, d: number): number => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(-6.25);
  const b = keep(0.0);
  const c = keep(0.0);
  yield* print(show(list<number>(a, b, c)));
  yield* print(show(rep(3, a, list<number>())));
  yield* print(rep(20000, b, list<number>()).len());
  yield* print(show(last_(list<number>(a, b, c), a)));
  yield* print(show(last_(list<number>(), b)));
  yield* print(show(rep(2000, c, list<number>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
