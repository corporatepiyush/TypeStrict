type Word = "zz" | "aa" | "mm";
const keep = (v: Word): Word => v;
const rep = (n: Int, x: Word, acc: List<Word>): List<Word> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Word>, d: Word): Word => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep("mm");
  const b = keep("aa");
  const c = keep("mm");
  yield* print(show(list<Word>(a, b, c)));
  yield* print(show(rep(3, a, list<Word>())));
  yield* print(rep(20000, b, list<Word>()).len());
  yield* print(show(last_(list<Word>(a, b, c), a)));
  yield* print(show(last_(list<Word>(), b)));
  yield* print(show(rep(2000, c, list<Word>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
