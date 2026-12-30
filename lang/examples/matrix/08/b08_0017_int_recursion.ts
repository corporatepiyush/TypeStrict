const keep = (v: Int): Int => v;
const rep = (n: Int, x: Int, acc: List<Int>): List<Int> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Int>, d: Int): Int => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(9223372036854775807);
  const b = keep(4);
  const c = keep(4);
  yield* print(show(list<Int>(a, b, c)));
  yield* print(show(rep(3, a, list<Int>())));
  yield* print(rep(20000, b, list<Int>()).len());
  yield* print(show(last_(list<Int>(a, b, c), a)));
  yield* print(show(last_(list<Int>(), b)));
  yield* print(show(rep(2000, c, list<Int>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
