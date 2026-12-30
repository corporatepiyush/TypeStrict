// A generic function declared inside another gives tuples and records over its own parameter.
type P<A> = { l: A; r: A };
const outer = (): string => {
  const twice = <A>(x: A): [A, A] => [x, x];
  const pairOf = <A>(x: A): P<A> => ({ l: x, r: x });
  const n: Int = 3;
  return show(twice(n)) + show(pairOf("a")) + show(twice(true)[1]);
};
export const main: Main = print(outer());
