// Programs that once gave a wrong answer, did not build or did not end. Each line of the
// output says what every setting of the compiler must agree on.

// an update inside `?:` inside a function must not write into the captured list
const updated = (n: Int): string => {
  const xs = filled(3, n);
  const seen = range(0, 3).map((i) => {
    const ys = i < 9 ? xs.set(0, xs.at(0) + 1) : xs;
    return ys.at(0);
  });
  return `${seen.sum()} ${xs.at(0)}`;
};
const aliased = (n: Int): Int => {
  const xs = filled(3, n);
  const rows = range(0, 2).map((i) => {
    const pick = i === 0 ? xs : filled(3, 0);
    return pick;
  });
  const ys = xs.set(0, 100);
  return rows.at(0).at(0) + ys.at(0);
};
const vector = (seed: Int): Int => {
  const v = vec(seed, seed + 1, seed + 2);
  const w = v.toList().set(0, 100);
  return w.at(0) + v.nth((0));
};
// the loop's own names never meet the program's
const n_ = 1000;
const upTo = (i: Int, n: Int): Int => i === n ? n_ : upTo(i + 1, n);
const sub = (a: Int, a_: Int): Int => a_ <= 0 ? a : sub(a - 1, a_ - 1);
const down = (i: Int, total: Int): Int => i === 0 ? total : match(i - 1).case(anything, (i_) => down(i_, total + 1)).end();
const v0_t2 = 1000;
const shifted = (xs: List<Int>): Int => xs.map((x) => x + v0_t2).filter((x) => x > 0).sum();
// a field read through a record is not read through a name that hides it
type World = { tasks: List<Int>; n: Int };
const hidden = (w: World, others: List<World>): Int => {
  const counted: World = { tasks: w.tasks, n: w.n + 1 };
  const seen = others.map((w) => {
    const first = counted.tasks.at(0);
    return first + w.n;
  });
  return seen.sum() + counted.n;
};
// a helper fused into its caller keeps the names it was written with
const labels = (xs: List<Int>): List<string> => xs.map((x) => text(x.toFloat()));
const relabel = (text: (n: number) => string): string => join(labels(range(0, 3)).map((s) => s + text(0.0)), ",");
// a float sum is the same fused or not
const big = (i: Int): number => i === 0 ? 1.0e16 : i === 4 ? -1.0e16 : 1.0;
const floats = (): string => {
  const list_ = range(0, 8).map(big);
  return `${list_.sum()} ${range(0, 8).map(big).sum()}`;
};
const nan = (): string => {
  const a = { x: 0.0 / 0.0 };
  const b = 1.5 < 2.5;
  return `${a === a} ${b === 1.5 < 2.5} ${1.0 / -0.0} ${10.0 * 1e308}`;
};
const same = <T>(x: T): T => x;
const doubled = (): string => `${range(0, 3).fold(list(1), (acc, i) => acc.concat(acc)).len()} ${join(range(0, 3).map(same).map((i) => i.show()), "")}`;

export const main: Main = print(
  updated(1),
  aliased(1).show(),
  vector(1).show(),
  `${upTo(0, 5)} ${sub(10, 3)} ${down(5, 0)}`,
  shifted(range(0, 3)).show(),
  hidden({ tasks: list(7), n: 0 }, list<World>({ tasks: list(500), n: 0 })).show(),
  relabel((n) => "!"),
  floats(),
  nan(),
  doubled(),
  list(1.0, 2.0).histogram(-1.0e308, 1.0e308, 4).map((n) => n.show()).fold("", (a, s) => a + s),
);
