const isEven = (n: Int): boolean => n === 0 ? true : isOdd(n - 1);
const isOdd = (n: Int): boolean => n === 0 ? false : isEven(n - 1);
type S = { tag: "a"; n: Int } | { tag: "b"; n: Int; text: string } | { tag: "done"; text: string };
const stepA = (s: S, count: Int): string => match(s, {
  a: (x) => stepB({ tag: "b", n: x.n, text: "from a" }, count + 1),
  b: () => "bad",
  done: (d) => d.text + count.show(),
});
const stepB = (s: S, count: Int): string => match(s, {
  b: (x) => x.n === 0 ? stepA({ tag: "done", text: "steps " }, count) : stepA({ tag: "a", n: x.n - 1 }, count),
  _: () => "bad",
});
export const main: Main = print(isEven(10000000), isOdd(7), stepA({ tag: "a", n: 3000000 }, 0), ignore("x").tag === "unit");
