// Sum types, checked integers, lists, proofs for division and indexing.
type Shape = { tag: "circle"; radius: Int } | { tag: "rect"; width: Int; height: Int };

const area = (shape: Shape): Int =>
  match(shape, {
    circle: (c) => c.radius * c.radius * 3,
    rect: (r) => r.width * r.height,
  });

const shapes = list<Shape>({ tag: "circle", radius: 2 }, { tag: "rect", width: 3, height: 4 });
const total = shapes.fold(0, (sum, shape) => sum + area(shape));

const average = (sum: Int, items: List<Shape>): Option<Int> => items.len().nonZero().map((count) => sum / count);

const names = nonEmpty("ada", "bob");
const fixed = vec("a", "b", "c");
const second = fixed.nth(1);
const picked = (items: List<string>, index: Int): string =>
  withVec(items, (v) => match(v.check(index), { some: (i) => v.get(i.value), none: () => "none" }));

// Controls for the refusals: zipping a vector with itself mapped keeps one length.
const paired = withVec(list(1, 2), (v) => v.zip(v.map((n) => n.show())).toList().len());

export const main: Main = print(total.show(), average(total, shapes).orElse(0).show(), names.head(), second, picked(names, 1), paired.show());
