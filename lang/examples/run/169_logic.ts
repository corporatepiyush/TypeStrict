import { Goal, Term, allOf, anyOf, emptyList, fields, fixpoint, fresh, joinOn, known, num, prepend, same, solve, word } from "std/logic";
const who = schema<string>();
const parent = (p: Term<string>, c: Term<string>): Goal => anyOf(
  allOf(same(p, known(who, "ann")), same(c, known(who, "bob"))),
  allOf(same(p, known(who, "bob")), same(c, known(who, "cid"))),
  allOf(same(p, known(who, "cid")), same(c, known(who, "dee"))),
);
const ancestor = (a: Term<string>, d: Term<string>): Goal => anyOf(
  parent(a, d),
  fresh<string>((mid) => allOf(parent(a, mid), ancestor(mid, d))),
);
// run "append" backwards: every way of cutting a list in two
const append_ = (l: Term<List<Int>>, r: Term<List<Int>>, out: Term<List<Int>>): Goal => anyOf(
  allOf(same(l, emptyList<Int>()), same(r, out)),
  fresh<Int>((h) => fresh<List<Int>>((t) => fresh<List<Int>>((rest) =>
    allOf(same(l, prepend(h, t)), same(out, prepend(h, rest)), append_(t, r, rest))))),
);
type Cut = { left: List<Int>; right: List<Int> };
type Shape = { tag: "leaf"; v: Int } | { tag: "node"; l: Int; r: Int };

type Edge = { from: string; to: string };
const byEdge: Ord<Edge> = derive<Edge>();
const edges = list<Edge>({ from: "a", to: "b" }, { from: "b", to: "c" }, { from: "c", to: "a" }, { from: "c", to: "d" });
const reach = fixpoint(byEdge, edges, (_, fresh) => joinOn(textOrd, fresh, edges, (p) => p.to, (e) => e.from, (p, e) => ({ from: p.from, to: e.to })));

export const main: Main = Do(function* () {
  const all = solve(who, 10, 10000, (d) => ancestor(known(who, "ann"), d));
  yield* print(match(all, { ok: (r) => join(r.value, " "), err: (e) => "gave up" }));
  const cuts = solve(schema<Cut>(), 10, 10000, (c) => fresh<List<Int>>((l) => fresh<List<Int>>((r) =>
    allOf(same(c, fields<Cut>({ left: l, right: r })), append_(l, r, known(schema<List<Int>>(), list(1, 2)))))));
  yield* print(match(cuts, { ok: (r) => join(r.value.map((c) => `${c.left.len().show()}+${c.right.len().show()}`), " "), err: (_) => "gave up" }));
  const shapes = solve(schema<Shape>(), 5, 1000, (s) => anyOf(
    fresh<Int>((v) => allOf(same(v, num(7)), same(s, fields<Shape>({ tag: word("leaf"), v: v })))),
    same(s, fields<Shape>({ tag: word("node"), l: num(1), r: num(2) }))));
  yield* print(match(shapes, { ok: (r) => join(r.value.map((s) => match(s, { leaf: (l) => `leaf ${l.v.show()}`, node: (n) => "node" })), ", "), err: (_) => "gave up" }));
  const forever = solve(who, 3, 200, (x) => ancestor(x, x));
  yield* print(match(forever, { ok: (r) => `found ${r.value.len().show()}`, err: (e) => `gave up with ${e.error.len().show()}` }));
  yield* print(reach.len().show(), join(reach.filter((e) => e.from === "a").map((e) => e.to), ""));
  return unit;
});
