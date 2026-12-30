type Node = { next: Option<Node>; v: Int };
const build = (k: Int, acc: Option<Node>): Option<Node> => k === 0 ? acc : build(k - 1, some({ next: acc, v: k }));
const total = (node: Option<Node>, acc: Int): Int => match(node, { none: () => acc, some: (s) => total(s.value.next, acc + s.value.v) });
export const main: Main = Do(function* () {
  yield* print(total(build(1000000, none()), 0));
  yield* print(build(1000000, none()) === build(1000000, none()));
  return yield* print(show(build(1000000, none())).length() > 1000000);
});
