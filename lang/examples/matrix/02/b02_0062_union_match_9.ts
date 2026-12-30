type Shape = { tag: "circle"; r: Int } | { tag: "rect"; w: Int; h: Int } | { tag: "dot" };
const area = (s: Shape): Int => match(s, { circle: (c) => 3 * c.r * c.r, rect: (r) => r.w * r.h, dot: () => 0 });
const note = (s: Shape): string => match(s)
  .case({ tag: "circle", r: 0 }, (_) => "empty")
  .when({ tag: "rect" }, (r) => r.w === r.h, (_) => "square")
  .else((_) => "other");
const named = (s: Shape): string => match(s, { dot: () => "d", _: (o) => `not dot: ${o.tag}` });
export const main: Main = Do(function* () {
const xs = list<Shape>({ tag: "rect", w: 4, h: 2 }, { tag: "circle", r: 1 }, { tag: "rect", w: 3, h: 3 }, { tag: "circle", r: 1 }, { tag: "circle", r: 0 });
  yield* print(show(xs));
  yield* print(show(xs.map(area)));
  yield* print(show(xs.map(note)));
  yield* print(show(xs.map(named)));
  yield* print(xs.map(area).sum());
  return yield* print(xs.filter((s) => s.tag === "rect").len());
});
