const keep = (v: boolean): boolean => v;
const rep = (n: Int, x: boolean, acc: List<boolean>): List<boolean> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<boolean>, d: boolean): boolean => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(true);
  const b = keep(true);
  const c = keep(false);
  yield* print(show(list<boolean>(a, b, c)));
  yield* print(show(rep(3, a, list<boolean>())));
  yield* print(rep(20000, b, list<boolean>()).len());
  yield* print(show(last_(list<boolean>(a, b, c), a)));
  yield* print(show(last_(list<boolean>(), b)));
  yield* print(show(rep(2000, c, list<boolean>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
