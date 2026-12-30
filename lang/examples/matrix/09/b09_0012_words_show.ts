type Word = "zz" | "aa" | "mm";
const keep = (v: Word): Word => v;
const all = Do(function* () {
  const a = keep("zz");
  const b = keep("mm");
  const c = keep("zz");
  yield* print(show(list<Word>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Word>(a, b, c)));
  yield* print(show(some<Word>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
