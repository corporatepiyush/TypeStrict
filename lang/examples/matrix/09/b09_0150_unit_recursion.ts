const keep = (v: Unit): Unit => v;
const rep = (n: Int, x: Unit, acc: List<Unit>): List<Unit> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Unit>, d: Unit): Unit => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(unit);
  const b = keep(unit);
  const c = keep(unit);
  yield* print(show(list<Unit>(a, b, c)));
  yield* print(show(rep(3, a, list<Unit>())));
  yield* print(rep(20000, b, list<Unit>()).len());
  yield* print(show(last_(list<Unit>(a, b, c), a)));
  yield* print(show(last_(list<Unit>(), b)));
  yield* print(show(rep(2000, c, list<Unit>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
