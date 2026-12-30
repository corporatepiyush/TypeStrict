type IntOrText = Int | string;
const keep = (v: [IntOrText, Int]): [IntOrText, Int] => v;
const rep = (n: Int, x: [IntOrText, Int], acc: List<[IntOrText, Int]>): List<[IntOrText, Int]> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<[IntOrText, Int]>, d: [IntOrText, Int]): [IntOrText, Int] => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(["back\\slash", 3]);
  const b = keep(["B", 1]);
  const c = keep(["é😀", 2]);
  yield* print(show(list<[IntOrText, Int]>(a, b, c)));
  yield* print(show(rep(3, a, list<[IntOrText, Int]>())));
  yield* print(rep(20000, b, list<[IntOrText, Int]>()).len());
  yield* print(show(last_(list<[IntOrText, Int]>(a, b, c), a)));
  yield* print(show(last_(list<[IntOrText, Int]>(), b)));
  yield* print(show(rep(2000, c, list<[IntOrText, Int]>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
