type Word = "zz" | "aa" | "mm";
const keep = (v: Option<Word>): Option<Word> => v;
const all = Do(function* () {
  const a = keep(some<Word>("mm"));
  const b = keep(none<Word>());
  const c = keep(none<Word>());
  const dv = dict<Int, Option<Word>>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Option<Word>>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<Option<Word>>(), (acc, _n, v) => acc.concat(list<Option<Word>>(v)))));
  return yield* print(dv === dict<Int, Option<Word>>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
