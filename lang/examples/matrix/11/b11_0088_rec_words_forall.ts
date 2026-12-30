type Word = "zz" | "aa" | "mm";
type RcWords = { x: Word; k: Int };
const keep = (v: RcWords): RcWords => v;
const all = Do(function* () {
  const a = keep({ x: "zz", k: 0 });
  const b = keep({ x: "mm", k: 3 });
  const c = keep({ x: "aa", k: 0 });
  yield* print(show(list<RcWords>(a, b, c)));
  yield* print(show(counterexample((v: RcWords) => v === v)));
  yield* print(show(counterexample((v: RcWords) => list<RcWords>(v).len() === 1)));
  yield* print(counterexample((v: RcWords) => show(v) === show(v)) === none());
  return yield* print(show(a));
});
export const main: Main = all;
