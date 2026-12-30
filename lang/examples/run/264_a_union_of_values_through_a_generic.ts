type V = Int | string;
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const keep = (v: V): V => v;
export const main: Main = print(show(apply((x: V): List<V> => list<V>(x, x), keep(1))));
