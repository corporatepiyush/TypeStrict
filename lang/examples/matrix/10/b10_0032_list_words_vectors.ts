type Word = "zz" | "aa" | "mm";
const keep = (v: List<Word>): List<Word> => v;
const all = Do(function* () {
  const a = keep(list<Word>("zz", "zz", "mm"));
  const b = keep(list<Word>("mm", "aa", "zz"));
  const c = keep(list<Word>("mm"));
  const vv = vec(a, b, c);
  yield* print(show(list<List<Word>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<List<Word>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
