// Records in a list, rebuilt with a few fields new: the second stage writes only those fields.
// Equal indices, an index the list does not have, and a value read before both writes all have to
// give what rebuilding the whole record would.
type P = { x: Int; v: Int; name: string };

const pull = (ps: List<P>, i: Int, j: Int): List<P> => {
  const a = ps.at(i);
  const b = ps.at(j);
  const d = a.x - b.x + 1;
  return ps
    .set(i, { x: a.x, v: a.v - d * b.x, name: a.name })
    .set(j, { x: b.x, v: b.v + d * a.x, name: b.name });
};
const step = (ps: List<P>, i: Int): List<P> =>
  ps.len() <= i ? ps : step(ps.update(i, (p) => ({ x: p.x + p.v, v: p.v, name: p.name })), i + 1);
const run = (ps: List<P>, n: Int): List<P> =>
  n <= 0 ? ps : run(step(pull(pull(ps, 0, 1), n % 3, n % 2), 0), n - 1);
const start = (): List<P> => list({ x: 1, v: 0, name: "a" }, { x: 2, v: 1, name: "b" }, { x: 3, v: -1, name: "c" });

export const main: Main = print(
  show(run(start(), 3)),
  show(pull(start(), 1, 1)),
  show(start().update(9, (p) => ({ x: p.x + 1, v: p.v, name: p.name }))),
);
