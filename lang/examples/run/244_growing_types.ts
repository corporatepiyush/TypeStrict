// Types and functions that call themselves at a larger type, and records holding themselves
// that are put in order and shown.
type Nested<T> = { tag: "flat"; v: T } | { tag: "nest"; n: Nested<List<T>> };
type Node = { next: Option<Node>; v: Int };

const depth = <T>(x: Nested<T>): Int => match(x, { flat: () => 0, nest: (q) => 1 + depth<List<T>>(q.n) });
const odd = <T>(x: T, n: Int): Int => (n === 0 ? 0 : even<List<T>>(list(x), n - 1) + 1);
const even = <T>(x: T, n: Int): Int => (n === 0 ? 0 : odd<Option<T>>(some(x), n - 1) + 1);
const push = (n: Int, to: Option<Node>): Node => ({ next: to, v: n });
const same_ = <T extends string | Int>(a: T, b: T): boolean => a === b;

export const main: Main = print(
  depth<Int>({ tag: "nest", n: { tag: "flat", v: list(1) } }),
  odd(1, 10),
  show(list(push(5, none()), push(1, some(push(0, none()))), push(1, none())).sorted()),
  same_<Int>(1, 1),
  same_("a", "b"),
);
