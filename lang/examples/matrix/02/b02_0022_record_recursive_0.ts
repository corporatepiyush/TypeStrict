type Node = { next: Option<Node>; v: Int };
const build = (k: Int, n: Int): Option<Node> => k === n ? none() : some({ next: build(k + 1, n), v: k });
const total = (node: Option<Node>): Int => match(node, { none: () => 0, some: (s) => s.value.v + total(s.value.next) });
export const main: Main = Do(function* () {
  yield* print(show(build(0, 0)));
  yield* print(total(build(0, 0)));
  yield* print(build(0, 0) === build(0, 0));
  return yield* print(build(0, 0) === build(1, 1));
});
