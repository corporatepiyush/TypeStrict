// Symbolic differentiation and simplification of expression trees (a classic of the Lisp
// benchmark suites, close to the rewriting in JetStream's earley-boyer): allocation and
// dispatch on unions.
type E =
  | { tag: "c"; v: Int }
  | { tag: "x" }
  | { tag: "add"; l: E; r: E }
  | { tag: "mul"; l: E; r: E };
const c = (v: Int): E => ({ tag: "c", v: v });
const x: E = { tag: "x" };
const isC = (e: E, v: Int): boolean => match(e, { c: (k) => k.v === v, _: () => false });
const add = (l: E, r: E): E => isC(l, 0) ? r : isC(r, 0) ? l : { tag: "add", l: l, r: r };
const mul = (l: E, r: E): E => isC(l, 0) || isC(r, 0) ? c(0) : isC(l, 1) ? r : isC(r, 1) ? l : { tag: "mul", l: l, r: r };
const d = (e: E): E => match(e, {
  c: (_) => c(0),
  x: () => c(1),
  add: (n) => add(d(n.l), d(n.r)),
  mul: (n) => add(mul(d(n.l), n.r), mul(n.l, d(n.r))),
});
const size = (e: E): Int => match(e, {
  add: (n) => size(n.l) + size(n.r) + 1,
  mul: (n) => size(n.l) + size(n.r) + 1,
  _: () => 1,
});
const value = (e: E, at: Int): Int => match(e, {
  c: (k) => k.v, x: () => at,
  add: (n) => value(n.l, at).addWrapping(value(n.r, at)),
  mul: (n) => value(n.l, at).mulWrapping(value(n.r, at)),
});
const power = (n: Int): E => n <= 0 ? c(1) : mul(add(x, c(n)), power(n - 1));
const thrice = (e: E): E => d(d(d(e)));
const round = (n: Int, sizes: Int, values: Int): string => {
  const result = thrice(power(9));
  return n <= 0 ? `${sizes.show()} ${values.show()}` : round(n - 1, sizes + size(result), values.addWrapping(value(result, 3)));
};
export const main: Main = round(2000, 0, 0);
