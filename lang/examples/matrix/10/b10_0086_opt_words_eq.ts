const held_ = <T>(x: T): T => x;
type Word = "zz" | "aa" | "mm";
const keep = (v: Option<Word>): Option<Word> => v;
const all = Do(function* () {
  const a = keep(some<Word>("mm"));
  const b = keep(none<Word>());
  const c = keep(some<Word>("zz"));
  yield* print(show(list<Option<Word>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(some<Word>("mm")));
  yield* print(list<Option<Word>>(a, b) === list<Option<Word>>(a, c));
  yield* print(some<Option<Word>>(a) === some<Option<Word>>(b));
  yield* print(some<Option<Word>>(c) === none<Option<Word>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
