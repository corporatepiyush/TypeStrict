const keep = (v: Between<0, 9>): Between<0, 9> => v;
const rep = (n: Int, x: Between<0, 9>, acc: List<Between<0, 9>>): List<Between<0, 9>> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Between<0, 9>>, d: Between<0, 9>): Between<0, 9> => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(6);
  const b = keep(1);
  const c = keep(8);
  yield* print(show(list<Between<0, 9>>(a, b, c)));
  yield* print(show(rep(3, a, list<Between<0, 9>>())));
  yield* print(rep(20000, b, list<Between<0, 9>>()).len());
  yield* print(show(last_(list<Between<0, 9>>(a, b, c), a)));
  yield* print(show(last_(list<Between<0, 9>>(), b)));
  yield* print(show(rep(2000, c, list<Between<0, 9>>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
