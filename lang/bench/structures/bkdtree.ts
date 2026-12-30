// A BKD tree: static k-d trees of doubling sizes, merged as points arrive, so that the
// structure takes insertions without ever becoming unbalanced.
import { Point, point, squared } from "./lib/points";
import { mix } from "./lib/drive";
type K =
  | { tag: "leaf" }
  | { tag: "node"; p: Point; left: K; right: K };
const leaf: K = { tag: "leaf" };
const coordinate = (p: Point, axis: Int): Int => axis === 0 ? p.x : p.y;
const build = (ps: List<Point>, axis: Int): K => {
  const n = ps.len();
  const keys = ps.enumerate().map((e) => coordinate(e.item, axis) * 1000000 + e.index).sorted();
  const sorted = keys.map((k) => ps.get(k % 1000000).orElse(point(0)));
  const middle = n.shiftRight(1);
  return n === 0 ? leaf : { tag: "node", p: sorted.get(middle).orElse(point(0)), left: build(sorted.take(middle), axis.xor(1)), right: build(sorted.drop(middle + 1), axis.xor(1)) };
};
const all = (t: K, out: List<Point>): List<Point> => match(t, { leaf: () => out, node: (n) => all(n.right, all(n.left, out).append(n.p)) });
type Level = { size: Int; tree: K };
const buffered = 64;
type B = { buffer: List<Point>; levels: List<Level> };
const setLevel = (ls: List<Level>, i: Int, l: Level): List<Level> => i < ls.len() ? ls.take(i).append(l).concat(ls.drop(i + 1)) : ls.append(l);
// carry the full buffer up through the occupied levels, as adding one does in binary
const carry = (ls: List<Level>, i: Int, points: List<Point>): List<Level> => {
  const here = ls.get(i).orElse({ size: 0, tree: leaf });
  return here.size === 0
    ? setLevel(ls, i, { size: points.len(), tree: build(points, 0) })
    : carry(setLevel(ls, i, { size: 0, tree: leaf }), i + 1, all(here.tree, points));
};
const insert = (b: B, p: Point): B => {
  const buffer = b.buffer.append(p);
  return buffer.len() < buffered ? { buffer: buffer, levels: b.levels } : { buffer: list<Point>(), levels: carry(b.levels, 0, buffer) };
};
const nearest = (t: K, x: Int, y: Int, axis: Int, best: Int): Int => match(t, {
  leaf: () => best,
  node: (n) => {
    const here = squared(n.p, x, y).min(best);
    const delta = (axis === 0 ? x : y) - coordinate(n.p, axis);
    const first = delta < 0 ? n.left : n.right;
    const second = delta < 0 ? n.right : n.left;
    const found = nearest(first, x, y, axis.xor(1), here);
    return delta * delta <= found ? nearest(second, x, y, axis.xor(1), found) : found;
  },
});
type Box = { count: Int; ids: Int };
const tally = (p: Point, x: Int, y: Int, reach: Int, found: Box): Box =>
  (p.x - x).abs() <= reach && (p.y - y).abs() <= reach ? { count: found.count + 1, ids: found.ids + p.id } : found;
const inside = (t: K, x: Int, y: Int, reach: Int, axis: Int, found: Box): Box => match(t, {
  leaf: () => found,
  node: (n) => {
    const centre = axis === 0 ? x : y;
    const here = coordinate(n.p, axis);
    const mine = tally(n.p, x, y, reach, found);
    const low = centre - reach <= here ? inside(n.left, x, y, reach, axis.xor(1), mine) : mine;
    return here <= centre + reach ? inside(n.right, x, y, reach, axis.xor(1), low) : low;
  },
});
const ask = (b: B, q: Int, hash: Int): Int => {
  const c = point(q + 1000000);
  const x = c.x;
  const y = c.y;
  const inBuffer = b.buffer.fold(9000000000000000, (best, p) => squared(p, x, y).min(best));
  const best = b.levels.fold(inBuffer, (d, l) => nearest(l.tree, x, y, 0, d));
  const start = b.buffer.fold({ count: 0, ids: 0 }, (f: Box, p) => tally(p, x, y, 2000, f));
  const box = b.levels.fold(start, (f: Box, l) => inside(l.tree, x, y, 2000, 0, f));
  return q < 300 ? ask(b, q + 1, mix(mix(mix(hash, best % 1000000007), box.count), box.ids % 1000000007)) : hash;
};
const run = (): string => {
  const b = range(0, 30000).fold({ buffer: list<Point>(), levels: list<Level>() }, (acc: B, i) => insert(acc, point(i)));
  return `30000 ${ask(b, 0, 0).show()}`;
};
export const main: Main = run();
