// ML modules in values: a record type is a signature, a generic function from one record to
// another is a functor. A bound (`R extends ...`) accepts any record with those fields.
type Stack<T> = { items: List<T> };
type StackOps<T> = {
  empty: Stack<T>;
  push: (s: Stack<T>, item: T) => Stack<T>;
  show: (s: Stack<T>) => string;
};
const makeStack = <T,>(element: Show<T>): StackOps<T> => ({
  empty: { items: list<T>() },
  push: (s: Stack<T>, item: T): Stack<T> => ({ items: s.items.append(item) }),
  show: (s: Stack<T>): string => join(s.items.map(element.show), ","),
});
const ints = makeStack<Int>({ show: (n: Int) => n.show() });
const words = makeStack<string>({ show: (w: string) => `'${w}'` });
const greet = <R extends { name: string }>(r: R): string => `hi ${r.name}`;
type User = { name: string; age: Int };
export const main: Main = Do(function* () {
  yield* print(ints.show(ints.push(ints.push(ints.empty, 1), 2)), words.show(words.push(words.empty, "a")));
  yield* print(greet<User>({ name: "ada", age: 36 }), greet({ name: "bo" }));
  return unit;
});
