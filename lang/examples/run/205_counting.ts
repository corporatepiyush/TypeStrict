// Reading a key and writing it again is one walk down the tree, and nothing else changes.
const words = (i: Int, n: Int, seen: Dict<Int, Int>, last: Dict<Int, Int>): string => {
  const key = (i * 7) % 997;
  const next = seen.set(key, seen.get(key).orElse(0) + 1);
  return i < n ? words(i + 1, n, next, last) : `${next.size()} ${next.get(7).orElse(-1)} ${last.size()}`;
};
const kept = (): string => {
  const one = dict<Int, Int>(intOrd).set(1, 10);
  const two = one.set(1, one.get(1).orElse(0) + 5);
  const k = 1;
  const three = two.set(k, two.get(k).orElse(0) * two.size() + one.get(k).orElse(0));
  return `${one.get(1).orElse(0)} ${two.get(1).orElse(0)} ${three.get(1).orElse(0)}`;
};
export const main: Main = `${words(0, 5000, dict<Int, Int>(intOrd), dict<Int, Int>(intOrd))} | ${kept()}`;
