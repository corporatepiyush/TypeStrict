// A generic type argument is learned from the record a callback returns, and a tuple is taken
// apart by name. Every part is checked by its printed value.
type Written<A> = { out: string; value: A };
const bind = <A, B>(w: Written<A>, f: (a: A) => Written<B>): Written<B> => {
  const next = f(w.value);
  return { out: w.out + next.out, value: next.value };
};
const swap = <A, B>([a, b]: [A, B]): [B, A] => [b, a];
const pairs = (xs: List<[string, Int]>): string => xs.map(([k, v]) => `${k}=${v}`).fold("", (a, b) => a + b);
const both_ = (p: [Int, Int]): Int => { const [a, b] = p; return a + b; };

export const main: Main = print(
  bind({ out: "a", value: 1 }, (n) => ({ out: "b", value: n + 1 })).value,
  pairs(list(["a", 1], ["b", 2])),
  show(swap<Int, string>([1, "x"])),
  both_([1, 2]),
);
