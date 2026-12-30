type Tree = { v: Int; kids: List<Tree> };
const keep = (v: Dict<Int, Tree>): Dict<Int, Tree> => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(dict<Int, Tree>().set(12, { v: 8, kids: list<Tree>() }).set(10, { v: 8, kids: list<Tree>({ v: 2, kids: list<Tree>({ v: 1, kids: list<Tree>() }, { v: 6, kids: list<Tree>() }) }, { v: 9, kids: list<Tree>() }) }));
  const b = keep(dict<Int, Tree>().set(18, { v: 4, kids: list<Tree>({ v: 7, kids: list<Tree>({ v: 9, kids: list<Tree>() }) }, { v: 1, kids: list<Tree>() }) }).set(4, { v: 7, kids: list<Tree>() }));
  const c = keep(dict<Int, Tree>().set(12, { v: 8, kids: list<Tree>() }).set(10, { v: 8, kids: list<Tree>({ v: 2, kids: list<Tree>({ v: 1, kids: list<Tree>() }, { v: 6, kids: list<Tree>() }) }, { v: 9, kids: list<Tree>() }) }));
  yield* print(show(list<Dict<Int, Tree>>(a, b, c)));
  yield* print(show(pick<Dict<Int, Tree>>(true, a, b)));
  yield* print(show(pick<Dict<Int, Tree>>(false, a, b)));
  yield* print(show(pair<Dict<Int, Tree>>(b, c)));
  yield* print(show(apply<Dict<Int, Tree>, List<Dict<Int, Tree>>>((x) => list<Dict<Int, Tree>>(x, x), a)));
  yield* print(show(twice<Dict<Int, Tree>>((x) => x, c)));
  return yield* print(show(pair<Dict<Int, Tree>>(a, b).map((x) => pick<Dict<Int, Tree>>(true, x, c))));
});
export const main: Main = all;
