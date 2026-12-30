// What stands for a missing value is worked out only when the value is missing; byte chains
// join in one step.
const heavy = (n: Int): Int => range(0, n).sum();
const pick = (xs: List<Int>, i: Int): Int => xs.get(i).orElse(heavy(1000) + xs.at(0));
const chain = (a: Bytes): Bytes => a.concat(utf8("-")).concat(a).concat(utf8("-")).concat(a);
export const main: Main = print(
  pick(list(5, 6), 1).show(),
  pick(list(5, 6), 9).show(),
  list<Int>().get(0).orElse(list(1).get(0).orElse(2)).show(),
  text(chain(utf8("ab")) === utf8("ab-ab-ab")),
);
