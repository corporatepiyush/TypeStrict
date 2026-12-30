// A cuckoo filter: 16-bit fingerprints, four to a bucket, two buckets an item. Unlike a
// Bloom filter it can forget.
import { hash } from "./lib/hash";
const buckets = 32768;
type F = List<Int>;
const fingerprint = (x: Int): Int => hash(x, 1).shiftRight(40).toIntWrapping().and(65535).max(1);
const first = (x: Int): Int => hash(x, 2).shiftRight(30).toIntWrapping().and(buckets - 1);
const other = (bucket: Int, fp: Int): Int => bucket.xor(hash(fp, 3).shiftRight(30).toIntWrapping().and(buckets - 1));
const slot = (bucket: Int, i: Int): Int => bucket * 4 + i;
const find = (f: F, bucket: Int, value: Int, i: Int): Int =>
  i >= 4 ? -1 : f.at(slot(bucket, i)) === value ? slot(bucket, i) : find(f, bucket, value, i + 1);
type Put = { filter: F; stored: boolean };
const place = (f: F, bucket: Int, fp: Int, kicks: Int): Put => {
  const free = find(f, bucket, 0, 0);
  const victim = slot(bucket, kicks.and(3));
  const evicted = f.at(victim);
  return free >= 0 ? { filter: f.set(free, fp), stored: true }
    : kicks > 500 ? { filter: f, stored: false }
    : place(f.set(victim, fp), other(bucket, evicted), evicted, kicks + 1);
};
const insert = (f: F, x: Int): Put => {
  const fp = fingerprint(x);
  const a = first(x);
  const b = other(a, fp);
  return place(f, find(f, a, 0, 0) >= 0 ? a : b, fp, 0);
};
const contains = (f: F, x: Int): boolean => {
  const fp = fingerprint(x);
  const a = first(x);
  return find(f, a, fp, 0) >= 0 || find(f, other(a, fp), fp, 0) >= 0;
};
const remove = (f: F, x: Int): F => {
  const fp = fingerprint(x);
  const a = first(x);
  const inFirst = find(f, a, fp, 0);
  const at = inFirst >= 0 ? inFirst : find(f, other(a, fp), fp, 0);
  return at >= 0 ? f.set(at, 0) : f;
};
type Run = { filter: F; lost: Int };
const fill = (run: Run, i: Int): Run => i < 100000 ? fill(one(run, i), i + 1) : run;
const one = (run: Run, i: Int): Run => {
  const lost = run.lost;
  const put = insert(run.filter, i);
  return { filter: put.filter, lost: put.stored ? lost : lost + 1 };
};
const forget = (f: F, i: Int): F => i < 50000 ? forget(remove(f, i), i + 1) : f;
const run = (): string => {
  const full = fill({ filter: filled(131072, 0), lost: 0 }, 0);
  const missed = range(0, 100000).count((i) => !contains(full.filter, i));
  const wrong = range(0, 100000).count((i) => contains(full.filter, i + 1000000));
  const after = forget(full.filter, 0);
  const stillThere = range(50000, 100000).count((i) => !contains(after, i));
  const ghosts = range(0, 50000).count((i) => contains(after, i));
  return `lost=${full.lost.show()} missed=${missed.show()} wrong_small=${text(wrong < 100)} kept=${stillThere.show()} ghosts_small=${text(ghosts < 50)}`;
};
export const main: Main = run();
