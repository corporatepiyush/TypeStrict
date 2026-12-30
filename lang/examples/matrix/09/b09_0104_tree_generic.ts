type Tree = { v: Int; kids: List<Tree> };
const keep = (v: Tree): Tree => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep({ v: 5, kids: list<Tree>({ v: 6, kids: list<Tree>({ v: 9, kids: list<Tree>() }) }) });
  const b = keep({ v: 0, kids: list<Tree>({ v: 5, kids: list<Tree>({ v: 7, kids: list<Tree>() }, { v: 2, kids: list<Tree>() }) }, { v: 6, kids: list<Tree>({ v: 7, kids: list<Tree>() }, { v: 3, kids: list<Tree>() }) }) });
  const c = keep({ v: 1, kids: list<Tree>({ v: 3, kids: list<Tree>() }) });
  yield* print(show(list<Tree>(a, b, c)));
  yield* print(show(pick<Tree>(true, a, b)));
  yield* print(show(pick<Tree>(false, a, b)));
  yield* print(show(pair<Tree>(b, c)));
  yield* print(show(apply<Tree, List<Tree>>((x) => list<Tree>(x, x), a)));
  yield* print(show(twice<Tree>((x) => x, c)));
  return yield* print(show(pair<Tree>(a, b).map((x) => pick<Tree>(true, x, c))));
});
export const main: Main = all;
