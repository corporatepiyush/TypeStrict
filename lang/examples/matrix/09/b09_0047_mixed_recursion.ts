type IntOrText = Int | string;
const keep = (v: IntOrText): IntOrText => v;
const rep = (n: Int, x: IntOrText, acc: List<IntOrText>): List<IntOrText> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<IntOrText>, d: IntOrText): IntOrText => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(-3);
  const b = keep(-3);
  const c = keep("q\"uote");
  yield* print(show(list<IntOrText>(a, b, c)));
  yield* print(show(rep(3, a, list<IntOrText>())));
  yield* print(rep(20000, b, list<IntOrText>()).len());
  yield* print(show(last_(list<IntOrText>(a, b, c), a)));
  yield* print(show(last_(list<IntOrText>(), b)));
  yield* print(show(rep(2000, c, list<IntOrText>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
