// A Roaring bitmap: the space is cut in blocks of 65536; a sparse block is a sorted list of
// values, a dense one a bitmap of 1024 words.
import { next, pick } from "./lib/drive";
type Container =
  | { tag: "array"; values: List<Int> }
  | { tag: "bits"; words: List<Integer<"u64">>; count: Int };
type R = Dict<Int, Container>;
const limit = 4096;
const zero: Integer<"u64"> = 0;
const one: Integer<"u64"> = 1;
const bit = (i: Int): Integer<"u64"> => one.shiftLeft(i.and(63));
const toBits = (values: List<Int>): Container => {
  const words = values.fold(filled(1024, zero), (w: List<Integer<"u64">>, v) => w.update(v.shiftRight(6), (x) => x.or(bit(v))));
  return { tag: "bits", words: words, count: values.len() };
};
const position = (values: List<Int>, v: Int, low: Int, high: Int): Int => {
  const middle = (low + high).shiftRight(1).max(0);
  return high <= low ? low : values.get(middle).orElse(0) < v ? position(values, v, middle + 1, high) : position(values, v, low, middle);
};
const addTo = (values: List<Int>, v: Int): Container => {
  const at = position(values, v, 0, values.len());
  const there = values.get(at).map((x) => x === v).orElse(false);
  const out = there ? values : values.insertAt(at, v);
  return limit < out.len() ? toBits(out) : { tag: "array", values: out };
};
const setBit = (words: List<Integer<"u64">>, count: Int, v: Int): Container => {
  const at = v.shiftRight(6);
  const old = words.get(at).orElse(zero);
  const there = old.and(bit(v)) !== zero;
  return there ? { tag: "bits", words: words, count: count }
    : { tag: "bits", words: words.set(at, old.or(bit(v))), count: count + 1 };
};
const add = (r: R, x: Int): R => {
  const high = x.shiftRight(16);
  const low = x.and(65535);
  const block = r.get(high).orElse({ tag: "array", values: list<Int>() });
  return r.set(high, match(block, { array: (a) => addTo(a.values, low), bits: (b) => setBit(b.words, b.count, low) }));
};
const cardinality = (c: Container): Int => match(c, { array: (a) => a.values.len(), bits: (b) => b.count });
const has = (c: Container, v: Int): boolean => match(c, {
  array: (a) => a.values.get(position(a.values, v, 0, a.values.len())).map((x) => x === v).orElse(false),
  bits: (b) => b.words.get(v.shiftRight(6)).orElse(zero).and(bit(v)) !== zero,
});
const andCount = (a: Container, b: Container): Int => match(a, {
  array: (x) => x.values.count((v) => has(b, v)),
  bits: (x) => match(b, {
    array: (y) => y.values.count((v) => has(a, v)),
    bits: (y) => x.words.zip(y.words).fold(0, (t, p) => t + p.first.and(p.second).onesCount()),
  }),
});
type Run = { set_: R; seed: Int };
const step = (run: Run, i: Int, stride: Int): Run => {
  const seed = next(run.seed);
  // most values crowd into three blocks, the rest spread thinly
  const dense = seed.shiftRight(4) % 4 < 3;
  const x = dense ? pick(seed, 190000) * stride % 196608 : pick(seed, 4000000);
  return i < 40000 ? step({ set_: add(run.set_, x), seed: seed }, i + 1, stride) : run;
};
const run = (): string => {
  const a = step({ set_: dict<Int, Container>(), seed: 33 }, 0, 1).set_;
  const b = step({ set_: dict<Int, Container>(), seed: 35 }, 0, 3).set_;
  const sizeA = a.fold(0, (t, _, c) => t + cardinality(c));
  const sizeB = b.fold(0, (t, _, c) => t + cardinality(c));
  const shared = a.fold(0, (t, k, c) => b.get(k).map((d) => t + andCount(c, d)).orElse(t));
  return `${sizeA.show()} ${sizeB.show()} ${shared.show()} ${(sizeA + sizeB - shared).show()}`;
};
export const main: Main = run();
