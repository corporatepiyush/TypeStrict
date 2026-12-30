type Pair<A, B> = { left: A; right: B };
const swap = <A, B>(p: Pair<A, B>): Pair<B, A> => ({ left: p.right, right: p.left });
const p: Pair<Int, string> = { left: 1, right: "one" };
const q = swap(p);
export const main: Main = print(q.left, q.right.show());
