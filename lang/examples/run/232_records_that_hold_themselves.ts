// A record may hold itself, directly or through another: a linked list, a pair that refer to
// each other, a generic chain. Old values stay what they were.
type Node = { next: Option<Node>; v: Int; seen: List<Int> };
type A = { b: Option<B>; v: Int };
type B = { a: Option<A>; w: Int };
type Chain<T> = { item: T; rest: Option<Chain<T>> };
const push = (n: Int, to: Option<Node>): Node => ({ next: to, v: n, seen: list(n) });
const sum = (n: Node): Int => n.v + match(n.next, { some: (m) => sum(m.value), none: () => 0 });
const length = <T>(c: Chain<T>): Int => 1 + match(c.rest, { some: (r) => length(r.value), none: () => 0 });
const build = (n: Int, to: Node): Node => n === 0 ? to : build(n - 1, push(n, some(to)));
const nodes = schema<Node>();
const first = build(3, push(0, none()));
const changed = { ...first, v: 100, seen: first.seen.append(9) };
const x: A = { b: some({ a: none(), w: 2 }), v: 1 };
const chain: Chain<string> = { item: "a", rest: some({ item: "b", rest: none() }) };
export const main: Main = print(
  sum(first), sum(changed), first.v, first.seen.len(), changed.seen.len(),
  first === build(3, push(0, none())), first === changed,
  show(x), length(chain),
  nodes.encode(push(1, some(push(2, none())))),
  match(nodes.decode(untrustedOf(utf8(nodes.encode(first)))), { ok: (v) => sum(v.value), err: (_) => -1 }),
);
