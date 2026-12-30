type Word = "zz" | "aa" | "mm";
const keep = (v: Option<Word>): Option<Word> => v;
const rep = (n: Int, x: Option<Word>, acc: List<Option<Word>>): List<Option<Word>> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Option<Word>>, d: Option<Word>): Option<Word> => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(some<Word>("aa"));
  const b = keep(some<Word>("aa"));
  const c = keep(none<Word>());
  yield* print(show(list<Option<Word>>(a, b, c)));
  yield* print(show(rep(3, a, list<Option<Word>>())));
  yield* print(rep(20000, b, list<Option<Word>>()).len());
  yield* print(show(last_(list<Option<Word>>(a, b, c), a)));
  yield* print(show(last_(list<Option<Word>>(), b)));
  yield* print(show(rep(2000, c, list<Option<Word>>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
