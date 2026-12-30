// Datalog fixpoint/joinOn + std/logic solve/fresh/holds + derive<T>() + NonEmptyList + view + Dict range queries.
import { Goal, Term, allOf, anyOf, fields, fixpoint, fresh, holds, joinOn, known, num, same, solve } from "std/logic";

type Edge = { readonly src: Int; readonly dst: Int };
const edgeOrd: Ord<Edge> = derive<Edge>();

const baseEdges = list<Edge>(
  { src: 1, dst: 2 },
  { src: 2, dst: 3 },
  { src: 3, dst: 4 },
  { src: 2, dst: 5 },
  { src: 5, dst: 4 },
);

const closure = fixpoint(edgeOrd, baseEdges, (_, freshEdges) =>
  joinOn(intOrd, freshEdges, baseEdges, (p) => p.dst, (e) => e.src, (p, e) => ({ src: p.src, dst: e.dst })),
);

const intSchema = schema<Int>();
type Pair = { readonly x: Int; readonly y: Int };
const pairSchema = schema<Pair>();

const digit = (t: Term<Int>): Goal => anyOf(same(t, num(1)), same(t, num(2)), same(t, num(3)), same(t, num(4)));
const solutions = solve(pairSchema, 10, 5000, (ans) =>
  fresh<Int>((x) => fresh<Int>((y) =>
    allOf(
      digit(x),
      digit(y),
      same(ans, fields<Pair>({ x, y })),
      holds(ans, pairSchema, (p) => p.x + p.y === 5 && p.x < p.y),
    ),
  )),
);

const solCount = match(solutions, { ok: (r) => r.value.len(), err: () => -1 });

const sumView = (xs: List<Int>): Int => match(view(xs), {
  nil: () => 0,
  cons: (c) => c.head + sumView(c.tail),
});

const sumDown = (n: Int): Total<Int> => n <= 0 ? 0 : n + sumDown(n - 1);

const ne = nonEmpty(10, 3, 25, 7, 14);
const d = closure.fold(dict<Int, Int>(intOrd), (acc, e) => acc.set(e.src * 10 + e.dst, e.dst));
const windowKeys = d.keysBetween(12, 34);
const knownCheck = solve(intSchema, 5, 1000, (t) => allOf(digit(t), same(t, known(intSchema, 3))));

export const main: Main = print(
  closure.len().show(),
  solCount.show(),
  sumView(ne).show(),
  sumDown(6).show(),
  ne.head().show(),
  ne.min(intOrd).show(),
  ne.max(intOrd).show(),
  d.firstKey().orElse(0).show(),
  d.lastKey().orElse(0).show(),
  windowKeys.len().show(),
  match(knownCheck, { ok: (r) => r.value.len().show(), err: () => "err" }),
);
