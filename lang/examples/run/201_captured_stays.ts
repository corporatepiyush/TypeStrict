// A list from outside a function is not the function's to change, even when an update
// inside it reaches the list through a conditional. Found by the fuzzer.
type Box = { readonly items: List<Int>; readonly other: List<Int> };
const show = (xs: List<Int>): string => join(xs.map((x) => x.show()), ",");
const fresh_ = (): List<Int> => range(0, 6);
const head_ = (xs: List<Int>): Int => xs.get(0).orElse(-1);
const total = (xs: List<Int>): Int => xs.fold(0, (a: Int, x) => (a * 3 + x) % 100003);
const poke = (xs: List<Int>): List<Int> => xs.set(0, head_(xs) + 100);
const either = (b: boolean, xs: List<Int>, ys: List<Int>): List<Int> => b ? xs : ys;
const wrap = (xs: List<Int>, ys: List<Int>): Box => ({ items: xs, other: ys });
const unwrap = (b: Box): List<Int> => b.items;
const writeRead = (w: List<Int>, r: List<Int>): List<Int> => w.set(0, total(r));
const identity = <T>(v: T): T => v;
const sumFrom = (xs: List<Int>, i: Int, t: Int): Int =>
  i < xs.len() ? sumFrom(xs, i + 1, t + xs.at(i)) : t;
const run = (): string => {
  const v1: List<Int> = fresh_();
  const v2: List<Int> = fresh_();
  const v3: List<Int> = v1.take(6).set(4, 31);
  const n4 = total(v3).show();
  const v5: List<Int> = v1.update(3, (v) => (v + total((true ? v2 : v2).set(4, 3))) % 1000);
  const v6: List<Int> = (true ? writeRead(v2.set(1, sumFrom(v2, 0, 0)), v3).set(2, v2.set(1, sumFrom(v2, 0, 0)).at(0)) : poke(fresh_()));
  const v7: List<Int> = unwrap(wrap(either(true, v1, v5).update(2, (v) => (v + total(unwrap(wrap(v6, v1)))) % 1000), v6));
  const b8: Box = identity<Box>(wrap(v6, v7));
  return `${n4} ${show(v6)} ${show(v1)} ${show(v3)} ${show(b8.other)}`;
};
export const main: Main = run();
