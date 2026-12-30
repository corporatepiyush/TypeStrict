// Integers take the operators, and `===` compares data all the way down.
type R = { count: Int; half: Byte };
const fact = (n: Int): Int => n <= 1 ? 1 : n * fact(n - 1);
const run = (): string => {
  const xs = list(1, 2, 3, 4);
  const total = xs.fold(0, (t, x) => t + x * x);
  const chained = total + 1 + 2 * 3 - 4;
  const s = chained % 7;
  const t = s + 100;
  const half: Int = 7 / 2;
  const negated = -t;
  const same = total === 30 && chained !== 0 && 3 < total;
  const b: Byte = 200;
  const r: R = { count: xs.len() - 1, half: b / 2 };
  const small = xs.filter((x) => x > 2).len();
  const f = 4 * 2.5 + 1.0;
  return `${fact(5).show()} ${total.show()} ${chained.show()} ${s.show()} ${t.show()} ${half.show()} ${negated.show()} ${text(same)} ${r.count.show()} ${r.half.show()} ${small.show()} ${text(f)} ${"a" + "b"}`;
};
export const main: Main = print(run());
