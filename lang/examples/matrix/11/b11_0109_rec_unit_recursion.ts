type RcUnit = { x: Unit; k: Int };
const keep = (v: RcUnit): RcUnit => v;
const rep = (n: Int, x: RcUnit, acc: List<RcUnit>): List<RcUnit> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<RcUnit>, d: RcUnit): RcUnit => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep({ x: unit, k: 0 });
  const b = keep({ x: unit, k: 3 });
  const c = keep({ x: unit, k: 0 });
  yield* print(show(list<RcUnit>(a, b, c)));
  yield* print(show(rep(3, a, list<RcUnit>())));
  yield* print(rep(20000, b, list<RcUnit>()).len());
  yield* print(show(last_(list<RcUnit>(a, b, c), a)));
  yield* print(show(last_(list<RcUnit>(), b)));
  yield* print(show(rep(2000, c, list<RcUnit>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
