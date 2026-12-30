type Word = "zz" | "aa" | "mm";
const keep = (v: Word): Word => v;
const all = Do(function* () {
  const a = keep("mm");
  const b = keep("aa");
  const c = keep("zz");
  yield* print(show(list<Word>(a, b, c)));
  yield* print(show(counterexample((v: Word) => v === v)));
  yield* print(show(counterexample((v: Word) => list<Word>(v).len() === 1)));
  yield* print(counterexample((v: Word) => show(v) === show(v)) === none());
  return yield* print(show(a));
});
export const main: Main = all;
