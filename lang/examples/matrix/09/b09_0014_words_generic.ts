type Word = "zz" | "aa" | "mm";
const keep = (v: Word): Word => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep("mm");
  const b = keep("mm");
  const c = keep("mm");
  yield* print(show(list<Word>(a, b, c)));
  yield* print(show(pick<Word>(true, a, b)));
  yield* print(show(pick<Word>(false, a, b)));
  yield* print(show(pair<Word>(b, c)));
  yield* print(show(apply<Word, List<Word>>((x) => list<Word>(x, x), a)));
  yield* print(show(twice<Word>((x) => x, c)));
  return yield* print(show(pair<Word>(a, b).map((x) => pick<Word>(true, x, c))));
});
export const main: Main = all;
