// An R*-tree of points: subtrees chosen by least overlap and area, splits chosen by margin
// and then overlap. (Forced reinsertion, the R*'s third rule, is left out.)
import { Point, point, squared } from "./lib/points";
import { mix } from "./lib/drive";
type Rect = { x0: Int; y0: Int; x1: Int; y1: Int };
type Node =
  | { tag: "leaf"; box: Rect; points: List<Point> }
  | { tag: "inner"; box: Rect; kids: List<Node> };
const most = 16;
const least = 6;
const nothing: Rect = { x0: 1000000, y0: 1000000, x1: -1000000, y1: -1000000 };
const dot = (p: Point): Rect => ({ x0: p.x, y0: p.y, x1: p.x, y1: p.y });
const union = (a: Rect, b: Rect): Rect => ({ x0: a.x0.min(b.x0), y0: a.y0.min(b.y0), x1: a.x1.max(b.x1), y1: a.y1.max(b.y1) });
const area = (r: Rect): Int => (r.x1 - r.x0).max(0) * (r.y1 - r.y0).max(0);
const margin = (r: Rect): Int => r.x1 - r.x0 + (r.y1 - r.y0);
const overlap = (a: Rect, b: Rect): Int =>
  (a.x1.min(b.x1) - a.x0.max(b.x0)).max(0) * (a.y1.min(b.y1) - a.y0.max(b.y0)).max(0);
const boxOf = (n: Node): Rect => match(n, { leaf: (l) => l.box, inner: (i) => i.box });
const boundPoints = (ps: List<Point>): Rect => ps.fold(nothing, (r: Rect, p) => union(r, dot(p)));
const boundNodes = (ns: List<Node>): Rect => ns.fold(nothing, (r: Rect, n) => union(r, boxOf(n)));
const leafOf = (ps: List<Point>): Node => ({ tag: "leaf", box: boundPoints(ps), points: ps });
const innerOf = (ns: List<Node>): Node => ({ tag: "inner", box: boundNodes(ns), kids: ns });

// the child to descend into: least growth of overlap, then of area, then least area
type Choice = { at: Int; overlapped: Int; grown: Int; size: Int };
const spread = (kids: List<Node>, i: Int, grown: Rect, was: Rect): Int =>
  kids.enumerate().fold(0, (t, e) => e.index === i ? t : t + (overlap(grown, boxOf(e.item)) - overlap(was, boxOf(e.item))));
const better = (a: Choice, b: Choice): boolean =>
  a.overlapped < b.overlapped || (a.overlapped === b.overlapped && (a.grown < b.grown || (a.grown === b.grown && a.size < b.size)));
const choose_ = (kids: List<Node>, p: Point, leaves: boolean): Int =>
  kids.enumerate().fold({ at: 0, overlapped: 9000000000000000, grown: 0, size: 0 }, (best: Choice, e) => {
    const was = boxOf(e.item);
    const grown = union(was, dot(p));
    const mine: Choice = { at: e.index, overlapped: leaves ? spread(kids, e.index, grown, was) : 0, grown: area(grown) - area(was), size: area(was) };
    return better(mine, best) ? mine : best;
  }).at;

// ---- splitting: choose the axis with the least total margin, then the cut with least overlap
type Sorted = { order: List<Int>; boxes: List<Rect> };
const sortBoxes = (boxes: List<Rect>, axis: Int): Sorted => {
  const order = boxes.enumerate().map((e) => (axis === 0 ? e.item.x0 + e.item.x1 : e.item.y0 + e.item.y1) * 1000 + e.index).sorted().map((k) => k % 1000);
  return { order: order, boxes: order.map((i) => boxes.get(i).orElse(nothing)) };
};
const bound_ = (rs: List<Rect>): Rect => rs.fold(nothing, union);
const margins = (s: Sorted, k: Int, total: Int): Int =>
  s.boxes.len() - least < k ? total
    : margins(s, k + 1, total + margin(bound_(s.boxes.take(k))) + margin(bound_(s.boxes.drop(k))));
type Cut = { at: Int; overlapped: Int; size: Int };
const bestCut = (s: Sorted, k: Int, best: Cut): Cut => {
  const a = bound_(s.boxes.take(k));
  const b = bound_(s.boxes.drop(k));
  const mine: Cut = { at: k, overlapped: overlap(a, b), size: area(a) + area(b) };
  const wins = mine.overlapped < best.overlapped || (mine.overlapped === best.overlapped && mine.size < best.size);
  return s.boxes.len() - least < k ? best : bestCut(s, k + 1, wins ? mine : best);
};
type Halves = { first: List<Int>; second: List<Int> };
const split = (boxes: List<Rect>): Halves => {
  const xs = sortBoxes(boxes, 0);
  const ys = sortBoxes(boxes, 1);
  const chosen = margins(xs, least, 0) <= margins(ys, least, 0) ? xs : ys;
  const cut = bestCut(chosen, least, { at: least, overlapped: 9000000000000000, size: 9000000000000000 });
  return { first: chosen.order.take(cut.at), second: chosen.order.drop(cut.at) };
};

// an insertion gives back one node, or two if it had to split
const points_ = (ps: List<Point>): List<Node> => {
  const halves = split(ps.map(dot));
  const take_ = (is: List<Int>): List<Point> => is.map((i) => ps.get(i).orElse(point(0)));
  return ps.len() <= most ? list(leafOf(ps)) : list(leafOf(take_(halves.first)), leafOf(take_(halves.second)));
};
const nodes_ = (ns: List<Node>): List<Node> => {
  const halves = split(ns.map(boxOf));
  const take_ = (is: List<Int>): List<Node> => is.map((i) => ns.get(i).orElse(leafOf(list<Point>())));
  return ns.len() <= most ? list(innerOf(ns)) : list(innerOf(take_(halves.first)), innerOf(take_(halves.second)));
};
const insertAt = (n: Node, p: Point): List<Node> => match(n, {
  leaf: (l) => points_(l.points.append(p)),
  inner: (i) => {
    const leaves = i.kids.get(0).map((k) => match(k, { leaf: (_) => true, inner: (_) => false })).orElse(true);
    const at = choose_(i.kids, p, leaves);
    const made = i.kids.get(at).map((k) => insertAt(k, p)).orElse(list<Node>());
    return nodes_(i.kids.take(at).concat(made).concat(i.kids.drop(at + 1)));
  },
});
const insert = (root: Node, p: Point): Node => {
  const made = insertAt(root, p);
  return made.len() === 1 ? made.get(0).orElse(root) : innerOf(made);
};

// ---- queries
const near = (r: Rect, x: Int, y: Int): Int => {
  const dx = (r.x0 - x).max(x - r.x1).max(0);
  const dy = (r.y0 - y).max(y - r.y1).max(0);
  return dx * dx + dy * dy;
};
const nearest = (n: Node, x: Int, y: Int, best: Int): Int => near(boxOf(n), x, y) < best
  ? match(n, {
      leaf: (l) => l.points.fold(best, (d, p) => squared(p, x, y).min(d)),
      inner: (i) => i.kids.fold(best, (d, k) => nearest(k, x, y, d)),
    })
  : best;
type Box = { count: Int; ids: Int };
const inside = (n: Node, q: Rect, found: Box): Box => {
  const r = boxOf(n);
  const apart = r.x1 < q.x0 || q.x1 < r.x0 || r.y1 < q.y0 || q.y1 < r.y0;
  return apart ? found : match(n, {
    leaf: (l) => l.points.fold(found, (f: Box, p) => q.x0 <= p.x && p.x <= q.x1 && q.y0 <= p.y && p.y <= q.y1 ? { count: f.count + 1, ids: f.ids + p.id } : f),
    inner: (i) => i.kids.fold(found, (f: Box, k) => inside(k, q, f)),
  });
};
const ask = (t: Node, q: Int, hash: Int): Int => {
  const c = point(q + 1000000);
  const best = nearest(t, c.x, c.y, 9000000000000000);
  const box = inside(t, { x0: c.x - 2000, y0: c.y - 2000, x1: c.x + 2000, y1: c.y + 2000 }, { count: 0, ids: 0 });
  return q < 300 ? ask(t, q + 1, mix(mix(mix(hash, best % 1000000007), box.count), box.ids % 1000000007)) : hash;
};
const run = (): string => {
  const t = range(0, 10000).fold(leafOf(list<Point>()), (acc: Node, i) => insert(acc, point(i)));
  return `10000 ${ask(t, 0, 0).show()}`;
};
export const main: Main = run();
