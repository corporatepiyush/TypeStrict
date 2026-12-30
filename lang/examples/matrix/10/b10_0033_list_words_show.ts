type Word = "zz" | "aa" | "mm";
const keep = (v: List<Word>): List<Word> => v;
const all = Do(function* () {
  const a = keep(list<Word>());
  const b = keep(list<Word>("aa", "aa", "mm"));
  const c = keep(list<Word>());
  yield* print(show(list<List<Word>>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<List<Word>>(a, b, c)));
  yield* print(show(some<List<Word>>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
