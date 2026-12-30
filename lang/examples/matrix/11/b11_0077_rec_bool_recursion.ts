type RcBool = { x: boolean; k: Int };
const keep = (v: RcBool): RcBool => v;
const rep = (n: Int, x: RcBool, acc: List<RcBool>): List<RcBool> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<RcBool>, d: RcBool): RcBool => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep({ x: false, k: 3 });
  const b = keep({ x: false, k: 1 });
  const c = keep({ x: true, k: 3 });
  yield* print(show(list<RcBool>(a, b, c)));
  yield* print(show(rep(3, a, list<RcBool>())));
  yield* print(rep(20000, b, list<RcBool>()).len());
  yield* print(show(last_(list<RcBool>(a, b, c), a)));
  yield* print(show(last_(list<RcBool>(), b)));
  yield* print(show(rep(2000, c, list<RcBool>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
