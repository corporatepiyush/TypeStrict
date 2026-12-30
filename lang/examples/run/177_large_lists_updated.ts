const mark = (flags: List<boolean>, at: Int, step: Int): List<boolean> =>
  flags.len() <= at ? flags : mark(flags.set(at, false), at + step, step);
const sieve = (flags: List<boolean>, p: Int, count: Int): Int =>
  flags.len() <= p ? count
  : flags.at(p) ? sieve(mark(flags, p * p, p), p + 1, count + 1)
  : sieve(flags, p + 1, count);

const bump = (counts: List<Int>, i: Int): List<Int> => i < 1000 ? bump(counts.update(i % 7, (n) => n + 1), i + 1) : counts;
export const main: Main = Do(function* () {
  yield* print(sieve(filled(20000, true), 2, 0).show());
  const c = bump(filled(7, 0), 0);
  yield* print(join(c.map((n) => n.show()), " "));
  const stack = list<string>().append("a").append("b").append("c");
  yield* print(stack.last().orElse("?"), stack.dropLast().len().show());
  const sorted = generate(10, (i) => i * 7 % 10).sorted().reverse().swap(0, 9);
  yield* print(join(sorted.map((n) => n.show()), ""));
  return unit;
});
