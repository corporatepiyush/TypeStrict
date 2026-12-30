// Generic functions as values, inside other functions and records, over conditional types, and
// calling themselves at ever larger types: Go holds these over `any`, and nothing shows it.
type Elem<T> = T extends List<infer I> ? I : T;
type Ids = { id: <T>(x: T) => T };
type F<A> = (a: A) => A;
const id = <T>(x: T): T => x;
const one = <A>(a: A): List<A> => list(a);
const keep = <T>(x: Elem<T>): Elem<T> => x;
const k = <A>(a: A): (<B>(b: B) => A) => <B>(b: B) => a;
const twice = (f: <A>(a: A) => List<A>): Int => f(1).len() + f("x").len();
const depth = <T>(x: T, n: Int): Int => n === 0 ? 0 : 1 + depth<List<T>>(list(x), n - 1);
const nest = <T>(x: T, n: Int): Int => n === 0 ? 0 : 1 + nest(list(x), n - 1);
const local = (n: Int): Int => {
  const mine = <T>(x: T): T => x;
  return mine(n) + mine("abc").length();
};
const ids: Ids = { id: <T>(x: T): T => x };
const next: F<Int> = (a) => a + 1;
const lists = (f: <A>(a: List<A>) => List<A>): string => join(f(list(1, 2, 3)).map((n) => n.show()), ",") + join(f(list("a", "b")), "");
const back = <A>(a: List<A>): List<A> => a.reverse();
export const main: Main = print(
  keep<List<Int>>(3), k(1)("x") + 1, k("s")(2), twice(one), depth(1, 3), nest("z", 4),
  local(5), ids.id(7) + 1, ids.id("q"), next(1), list(id).len(), lists(back),
);
