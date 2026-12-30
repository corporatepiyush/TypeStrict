// One workload for every ordered set: a seeded mix of insertions and removals, then a
// summary that depends on exactly which keys are left.
export type SetOps<S> = {
  empty: S;
  insert: (set: S, key: Int) => S;
  remove: (set: S, key: Int) => S;
  has: (set: S, key: Int) => boolean;
  keys: (set: S) => List<Int>;
  sound: (set: S) => boolean;
};

export const next = (seed: Int): Int => (seed * 1103515245 + 12345) % 2147483648;
export const pick = (seed: Int, range_: NonZero): Int => seed.shiftRight(8) % range_;
export const mix = (hash: Int, value: Int): Int => (hash * 131 + value) % 1000000007;

type Run<S> = { set: S; seed: Int };
const step = <S>(ops: SetOps<S>, run: Run<S>, i: Int, n: Int): Run<S> => {
  const seed = next(run.seed);
  const key = pick(seed, 5003);
  const removing = seed.shiftRight(3) % 3 === 0;
  return i < n
    ? step<S>(ops, { set: removing ? ops.remove(run.set, key) : ops.insert(run.set, key), seed: seed }, i + 1, n)
    : run;
};

export const summary = <S>(ops: SetOps<S>, set: S): string => {
  const keys = ops.keys(set);
  const hits = range(0, 5003).count((k) => k % 7 === 0 && ops.has(set, k));
  return `size=${keys.len().show()} hash=${keys.fold(0, mix).show()} min=${keys.get(0).orElse(-1).show()} max=${keys.last().orElse(-1).show()} hits=${hits.show()} sound=${text(ops.sound(set))}`;
};

export const drive = <S>(ops: SetOps<S>): string => {
  const half = step<S>(ops, { set: ops.empty, seed: 1 }, 0, 30000);
  const all = step<S>(ops, half, 0, 30000);
  return `${summary<S>(ops, half.set)}\n${summary<S>(ops, all.set)}`;
};
