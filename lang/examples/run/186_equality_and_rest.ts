// `===` compares data all the way down, and `_` takes the cases of a `match` not written.
type P = { x: Int; y: Int };
type S = { name: string; tags: List<string> };
type Shape = { tag: "circle"; r: Int } | { tag: "square"; s: Int } | { tag: "dot" };
const size = (s: Shape): Int => match(s, { circle: (c) => 3 * c.r * c.r, _: () => 0 });
const named = (s: Shape): string => match(s, { dot: () => "dot", _: (other) => other.tag });
const run = (): string => {
  const a: P = { x: 1, y: 2 };
  const same: P = { x: 1, y: 2 };
  const s: S = { name: "n", tags: list("a", "b") };
  const t: S = { name: "n", tags: list("a", "b") };
  const d: Shape = { tag: "dot" };
  const o: Option<Int> = some(3);
  const got = match(o, { some: (v) => v.value + 1, _: () => 0 });
  return `${a === same} ${s === t} ${s !== t} ${list(1, 2) === list(1, 2)} ${o === some(3)} ${o === none()} ${size({ tag: "circle", r: 2 })} ${size(d)} ${named(d)} ${named({ tag: "square", s: 1 })} ${got}`;
};
export const main: Main = print(run());
