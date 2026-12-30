type Shape = { tag: "dot" } | { tag: "line"; n: Int };
type Drawn = Shape | { tag: "none" };
const up = (s: Shape): Drawn => s;
const len = (d: Drawn): Int => match(d, { dot: () => 0, line: (l) => l.n, none: () => -1 });
export const main: Main = Do(function* () {
  yield* print(len(up({ tag: "dot" })));
  yield* print(len(up({ tag: "line", n: 1 })));
  yield* print(len({ tag: "none" }));
  return yield* print(show(list<Drawn>({ tag: "none" }, up({ tag: "dot" }))));
});
