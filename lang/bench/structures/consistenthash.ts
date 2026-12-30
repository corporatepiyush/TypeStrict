// Consistent hashing: servers own many points of a ring, a key goes to the next point.
import { mix } from "./lib/drive";
const ringSize = 1073741824;
const scramble = (x: Int): Int => {
  const a = x.mulWrapping(-7046029254386353131);
  return a.xor(a.shiftRight(29)).and(ringSize - 1);
};
type Ring = Dict<Int, Int>;
const points = 160;
const addServer = (r: Ring, server: Int, i: Int): Ring =>
  i < points ? addServer(r.set(scramble(server * 1000003 + i), server), server, i + 1) : r;
const removeServer = (r: Ring, server: Int, i: Int): Ring =>
  i < points ? removeServer(r.remove(scramble(server * 1000003 + i)), server, i + 1) : r;
const owner = (r: Ring, key: Int): Int => {
  const point = match(r.ceilingKey(scramble(key + 77)), { some: (p) => p.value, none: () => r.firstKey().orElse(0) });
  return r.get(point).orElse(-1);
};
const placed = (r: Ring): List<Int> => range(0, 100000).map((k) => owner(r, k));
const run = (): string => {
  const ten = range(0, 10).fold(dict<Int, Int>(), (r, s) => addServer(r, s, 0));
  const before = placed(ten);
  const after = placed(removeServer(ten, 3, 0));
  // only the keys of the server that left may move
  const moved = before.zip(after).count((p) => p.first !== p.second);
  const wrong = before.zip(after).count((p) => p.first !== 3 && p.first !== p.second);
  const loads = range(0, 10).map((s) => before.count((o) => o === s));
  return `${ten.size().show()} moved=${moved.show()} wrong=${wrong.show()} hash=${before.fold(0, mix).show()} least=${text(loads.fold(100000, (m, n) => m.min(n)) > 5000)}`;
};
export const main: Main = run();
