// A union built from another union, arms of `match` that give a type parameter, and values a
// hundred thousand links deep that are compared and shown.
type X = { tag: "a" } | { tag: "b"; n: Int };
type Z = X | { tag: "c" };
type N = { next: Option<N>; v: Int };

const orElse_ = <A>(o: Option<A>, d: A): A => match(o, { some: (x) => x.value, none: () => d });
const mk = (n: Int, acc: N): N => (n === 0 ? acc : mk(n - 1, { next: some(acc), v: n }));
const deep = (): N => mk(100000, { next: none(), v: 0 });

export const main: Main = print(
  orElse_(some(1), 0),
  show(list<Z>({ tag: "c" }, { tag: "a" })),
  deep() === deep(),
  show(deep()).length(),
);
