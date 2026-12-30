// Generic functions handed on as values, results worked out by conditional types, and generic
// records and tuples meeting the named ones.
type Box<A> = { item: A };
type Mapper = <A, B>(b: Box<A>, f: (a: A) => B) => Box<B>;
type Elem<T> = T extends List<infer I> ? I : T;
type Named = { name: string; n: Int };

const mapBox: Mapper = <A, B>(b: Box<A>, f: (a: A) => B): Box<B> => ({ item: f(b.item) });
const twice = (m: Mapper, n: Int): string => show(m(m({ item: n }, (x) => x + 1), (x) => `${x}!`));
const same_ = <R extends { name: string }>(r: R): R => r;
const firstOr = <T>(x: List<T>, d: T): Elem<List<T>> => x.get(0).orElse(d);
const keep = <T>(x: List<T> extends List<infer I> ? I : never): T => x;
const swap = <A, B>(p: [A, B]): [B, A] => [p[1], p[0]];

const q: [Int, string] = [1, "a"];
const r: [string, Int] = swap(q);

export const main: Main = print(
  twice(mapBox, 1),
  show(list<Named>({ name: "a", n: 1 }).map(same_)),
  firstOr(list(1, 2), 0) + 1,
  firstOr(list("s"), ""),
  keep<Int>(3),
  show(r),
);
