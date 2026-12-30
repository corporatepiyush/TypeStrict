// Keys are kept in the order of their data, and `show` writes any data.
type Point = { x: Int; y: Int };
type Shape = { tag: "circle"; at: Point; r: Int } | { tag: "dot"; at: Point };
const points = list({ x: 2, y: 1 }, { x: 1, y: 9 }, { x: 2, y: 0 }, { x: 1, y: 9 });
const seen = points.fold(dict<Point, Int>(), (d, p) => d.set(p, d.get(p).orElse(0) + 1));
const byX = points.groupBy((p) => p.x);
export const main: Main = print(
  show(seen.keys()), show(points.unique()), show(byX.get(2).orElse(list<Point>())),
  show(list<Shape>({ tag: "circle", at: { x: 0, y: 0 }, r: 3 }, { tag: "dot", at: { x: 1, y: 1 } })),
  show(some("a")), show(2.5), dict<string, Int>().set("b", 1).set("a", 2).keys().fold("", (s, k) => s + k),
);
