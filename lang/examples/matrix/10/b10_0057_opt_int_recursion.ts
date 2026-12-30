const keep = (v: Option<Int>): Option<Int> => v;
const rep = (n: Int, x: Option<Int>, acc: List<Option<Int>>): List<Option<Int>> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Option<Int>>, d: Option<Int>): Option<Int> => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(some<Int>(-1));
  const b = keep(none<Int>());
  const c = keep(some<Int>(6));
  yield* print(show(list<Option<Int>>(a, b, c)));
  yield* print(show(rep(3, a, list<Option<Int>>())));
  yield* print(rep(20000, b, list<Option<Int>>()).len());
  yield* print(show(last_(list<Option<Int>>(a, b, c), a)));
  yield* print(show(last_(list<Option<Int>>(), b)));
  yield* print(show(rep(2000, c, list<Option<Int>>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
