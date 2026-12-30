const held_ = <T>(x: T): T => x;
type Word = "zz" | "aa" | "mm";
const keep = (v: Word): Word => v;
const all = Do(function* () {
  const a = keep("mm");
  const b = keep("zz");
  const c = keep("aa");
  yield* print(show(list<Word>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep("mm"));
  yield* print(list<Word>(a, b) === list<Word>(a, c));
  yield* print(some<Word>(a) === some<Word>(b));
  yield* print(some<Word>(c) === none<Word>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
