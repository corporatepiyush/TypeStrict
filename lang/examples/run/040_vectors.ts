const xs = vec(1, 2, 3);
const labels = vec("a", "b", "c");
const dot = withVec(list(4, 5, 6), (v) => v.zip(v.map((n) => n + 1)).toList().fold(0, (acc, p) => acc + p.first * p.second));
const at = (i: Int): string => withVec(list("x", "y"), (v) => match(v.check(i), { some: (f) => v.get(f.value), none: () => "out" }));
export const main: Main = print(xs.nth(2).show(), labels.nth(0), dot.show(), at(1), at(5), xs.toList().len().show());
