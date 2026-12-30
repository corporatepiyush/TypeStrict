type Point = { x: Int; y: Int };
const byX: Ord<Point> = {
  equals: (a, b) => a.x === b.x,
  compare: (a, b) => a.x < b.x ? { tag: "less" } : a.x === b.x ? { tag: "equal" } : { tag: "greater" },
};
const showPoint: Show<Point> = { show: (p) => "(" + p.x.show() + "," + p.y.show() + ")" };
const points = nonEmpty<Point>({ x: 3, y: 1 }, { x: 1, y: 2 }, { x: 2, y: 3 });
export const main: Main = print(join(points.sortBy(byX).map(showPoint.show), " "), showPoint.show(points.max(byX)));
