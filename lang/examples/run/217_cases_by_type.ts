// Asking which case a value is, and ordering cases, the same at every level.
type Shape = { tag: "dot" } | { tag: "box"; side: Int } | { tag: "ring"; r: Int; inner: Shape } | { tag: "none" };
const dot: Shape = { tag: "dot" };
const isBox = (s: Shape): boolean => s.tag === "box";
const shapes = list<Shape>({ tag: "ring", r: 2, inner: { tag: "dot" } }, { tag: "box", side: 3 }, { tag: "none" }, { tag: "dot" }, { tag: "box", side: 1 }, { tag: "ring", r: 2, inner: { tag: "box", side: 0 } });
export const main: Main = print(
  join(shapes.sorted().map((s) => s.tag + ""), ","),
  shapes.count(isBox).show(),
  shapes.count((s) => s.tag !== "none").show(),
  shapes.filter((s) => s === dot).len().show(),
);
