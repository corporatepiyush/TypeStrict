// A sorted set by score, as Redis has: members with scores, read back in score order.
import { next, pick, mix } from "./lib/drive";
// the order is held as one integer, score first: scores below 10^6, members below 10^5
const span = 100000;
type Z = { scores: Dict<Int, Int>; order: Dict<Int, Int> };
const rank = (score: Int, member: Int): Int => score * span + member;
const put = (z: Z, member: Int, score: Int): Z => {
  const order = match(z.scores.get(member), { none: () => z.order, some: (old) => z.order.remove(rank(old.value, member)) });
  return { scores: z.scores.set(member, score), order: order.set(rank(score, member), member) };
};
const drop_ = (z: Z, member: Int): Z => match(z.scores.get(member), {
  none: () => z,
  some: (old) => ({ scores: z.scores.remove(member), order: z.order.remove(rank(old.value, member)) }),
});
const byScore = (z: Z, low: Int, high: Int): List<Int> =>
  z.order.keysBetween(rank(low, 0), rank(high, span - 1)).map((k) => z.order.get(k).orElse(0));
type Run = { z: Z; seed: Int };
const step = (run: Run, i: Int): Run => {
  const seed = next(run.seed);
  const member = pick(seed, 5000);
  const score = seed.shiftRight(4) % 100000;
  const removing = seed.shiftRight(3) % 6 === 0;
  return i < 60000
    ? step({ z: removing ? drop_(run.z, member) : put(run.z, member, score), seed: seed }, i + 1)
    : run;
};
const probe = (z: Z, i: Int, hash: Int): Int => {
  const low = i * 997 % 100000;
  return i < 2000 ? probe(z, i + 1, byScore(z, low, low + 200).fold(hash, mix)) : hash;
};
const run = (): string => {
  const z = step({ z: { scores: dict<Int, Int>(), order: dict<Int, Int>() }, seed: 11 }, 0).z;
  const all = z.order.fold(0, (h, _, member) => mix(h, member));
  return `${z.scores.size().show()} ${z.order.size().show()} ${all.show()} ${probe(z, 0, 0).show()}`;
};
export const main: Main = run();
