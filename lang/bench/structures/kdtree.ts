// A k-d tree built by median splits: nearest neighbour and box queries.
import { Point, point, squared } from "./lib/points";
import { mix } from "./lib/drive";
type K =
  | { tag: "leaf" }
  | { tag: "node"; p: Point; left: K; right: K };
const leaf: K = { tag: "leaf" };
const coordinate = (p: Point, axis: Int): Int => axis === 0 ? p.x : p.y;
// sorting one packed integer per point is the whole cost of a level
const build = (ps: List<Point>, axis: Int): K => {
  const n = ps.len();
  const keys = ps.enumerate().map((e) => coordinate(e.item, axis) * 1000000 + e.index).sorted();
  const sorted = keys.map((k) => ps.get(k % 1000000).orElse(point(0)));
  const middle = n.shiftRight(1);
  return n === 0 ? leaf : { tag: "node", p: sorted.get(middle).orElse(point(0)), left: build(sorted.take(middle), axis.xor(1)), right: build(sorted.drop(middle + 1), axis.xor(1)) };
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
const inside = (t: K, x: Int, y: Int, reach: Int, axis: Int, found: Box): Box => match(t, {
  leaf: () => found,
  node: (n) => {
    const centre = axis === 0 ? x : y;
    const here = coordinate(n.p, axis);
    const mine: Box = (n.p.x - x).abs() <= reach && (n.p.y - y).abs() <= reach ? { count: found.count + 1, ids: found.ids + n.p.id } : found;
    const low = centre - reach <= here ? inside(n.left, x, y, reach, axis.xor(1), mine) : mine;
    return here <= centre + reach ? inside(n.right, x, y, reach, axis.xor(1), low) : low;
  },
});
const ask = (t: K, q: Int, hash: Int): Int => {
  const c = point(q + 1000000);
  const best = nearest(t, c.x, c.y, 0, 9000000000000000);
  const box = inside(t, c.x, c.y, 2000, 0, { count: 0, ids: 0 });
  return q < 300 ? ask(t, q + 1, mix(mix(mix(hash, best % 1000000007), box.count), box.ids % 1000000007)) : hash;
};
const run = (): string => {
  const t = build(range(0, 30000).map(point), 0);
  return `30000 ${ask(t, 0, 0).show()}`;
};
export const main: Main = run();
