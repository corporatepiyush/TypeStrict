// Datalog `fixpoint` + `joinOn` + Typed Logic Programming (`Term<T>`, `Goal`, `fresh`, `allOf`,
// `anyOf`, `fields`, `same`, `solve`, `holds`) + Haskell `derive<T>()` (`Ord<T> & Show<T>`)
// + `field` lenses + `validate` applicative + `Dict` ordered maps.
// 120-node layered call/dependency graph (with cycles + weights), transitive closure & shortest-hop
// reachability across 10 graph perturbations, 40 constraint/unification queries, and invariant validation.

import { Goal, Term, allOf, anyOf, fields, fixpoint, fresh, holds, joinOn, known, num, same, solve, word } from "std/logic";

type Edge = { readonly from: Int; readonly to: Int; readonly weight: Int };
type Pair = { readonly from: Int; readonly to: Int };
type HopFact = { readonly from: Int; readonly to: Int; readonly hops: Int };
type HopStat = { readonly minHops: Int; readonly maxHops: Int; readonly paths: Int };

type PerturbSummary = {
  readonly p: Int;
  readonly edgeCount: Int;
  readonly reachCount: Int;
  readonly cycleNodes: Int;
  readonly hopPairs: Int;
  readonly minHopSum: Int;
  readonly weightSum: Int;
};

type RoutePlan =
  | { readonly tag: "twoHop"; readonly src: Int; readonly mid: Int; readonly dst: Int; readonly tier: string; readonly cost: Int }
  | { readonly tag: "threeHop"; readonly src: Int; readonly mid1: Int; readonly mid2: Int; readonly dst: Int; readonly tier: string; readonly cost: Int };

type InvErr =
  | { readonly tag: "tooFewEdges" }
  | { readonly tag: "reachUnderEdges" }
  | { readonly tag: "noCycles" }
  | { readonly tag: "badHops" };

const byPair: Ord<Pair> & Show<Pair> = derive<Pair>();
const byHopFact: Ord<HopFact> & Show<HopFact> = derive<HopFact>();
const bySummary: Ord<PerturbSummary> & Show<PerturbSummary> = derive<PerturbSummary>();
const byRoute: Ord<RoutePlan> & Show<RoutePlan> = derive<RoutePlan>();

const intSchema = schema<Int>();
const strSchema = schema<string>();
const routeSchema = schema<RoutePlan>();

const NODES: Positive = 120;
const LAYER_SIZE: Positive = 20; // 6 layers x 20 nodes = 120 nodes
const SPAN: Positive = 100; // NODES - LAYER_SIZE
const MAX_HOPS: Int = 8;

// Build base 120-node layered dependency graph with forward links, skip links, and local cycles.
const buildBaseEdges = (): List<Edge> => {
  const forward1 = range(0, NODES - LAYER_SIZE).map((u) => {
    const v = u + LAYER_SIZE;
    return { from: u, to: v, weight: 1 + ((u * 7 + v * 3) % 17) };
  });
  const forward2 = range(0, NODES - LAYER_SIZE)
    .filter((u) => ((u / LAYER_SIZE) + (u % LAYER_SIZE)) % 4 !== 0)
    .map((u) => {
      const layer = u / LAYER_SIZE;
      const slot = u % LAYER_SIZE;
      const v = (layer + 1) * LAYER_SIZE + ((slot + 1 + (layer % 3)) % LAYER_SIZE);
      return { from: u, to: v, weight: 2 + ((u * 11 + v * 5) % 19) };
    });
  const forward3 = range(0, NODES - LAYER_SIZE * 2)
    .filter((u) => u % 2 === 0)
    .map((u) => {
      const layer = u / LAYER_SIZE;
      const slot = u % LAYER_SIZE;
      const v = (layer + 2) * LAYER_SIZE + ((slot + 3) % LAYER_SIZE);
      return { from: u, to: v, weight: 3 + ((u * 13 + v * 7) % 19) };
    });
  // Local 3-cycles inside odd layers (layers 1, 3, 5) for slots 0..2, 5..7, 10..12, 15..17.
  const cycles = range(0, NODES)
    .filter((u) => ((u / LAYER_SIZE) % 2 === 1) && ((u % LAYER_SIZE) % 5 < 3))
    .map((u) => {
      const layer = u / LAYER_SIZE;
      const slot = u % LAYER_SIZE;
      const groupBase = (slot / 5) * 5;
      const nextSlot = groupBase + ((slot % 5) + 1) % 3;
      const v = layer * LAYER_SIZE + nextSlot;
      return { from: u, to: v, weight: 3 + ((u * 5 + v * 2) % 11) };
    });
  return forward1.concat(forward2).concat(forward3).concat(cycles);
};

// Apply perturbation `p` (0..9) using `field` lenses to update weights & redirect selected edges,
// plus inject cross-layer bridge edges.
const perturbEdges = (base: List<Edge>, p: Int): List<Edge> => {
  const updated = base.enumerate().map((item) => {
    const e = item.item;
    const idx = item.index;
    const bumped = field(e, (x) => x.weight).update((w) => 1 + ((w + p * 3 + idx) % 23));
    return idx % 19 === p % 19
      ? field(bumped, (x) => x.to).set(((xTo(bumped) + 1 + p) % NODES))
      : bumped;
  });
  const bridges = range(0, 6).map((k) => {
    const from = ((p * 17 + k * 23) % SPAN);
    const to = from + LAYER_SIZE + ((p + k) % 3);
    const boundedTo = to < NODES ? to : NODES - 1;
    return { from, to: boundedTo, weight: 4 + ((p * 7 + k * 5) % 13) };
  });
  return updated.concat(bridges);
};

const xTo = (e: Edge): Int => e.to;

// Compute full transitive closure and shortest-hop reachability via Datalog `fixpoint` + `joinOn`.
const analyzePerturbation = (base: List<Edge>, p: Int): PerturbSummary => {
  const edges = perturbEdges(base, p);
  const weightSum = edges.map((e) => e.weight).sum();

  // 1. Full transitive closure (handles cycles cleanly via Datalog semi-naive fixpoint).
  const seedReach = edges.map((e) => ({ from: e.from, to: e.to }));
  const reach = fixpoint(byPair, seedReach, (_, freshPairs) =>
    joinOn(intOrd, freshPairs, edges, (r) => r.to, (e) => e.from, (r, e) => ({ from: r.from, to: e.to })),
  );
  const cycleNodes = reach.count((r) => r.from === r.to);

  // 2. Bounded shortest-hop reachability (1..MAX_HOPS) via Datalog `fixpoint` + `joinOn`.
  const seedHops = edges.map((e) => ({ from: e.from, to: e.to, hops: 1 }));
  const hopFacts = fixpoint(byHopFact, seedHops, (_, freshHops) =>
    joinOn(
      intOrd,
      freshHops.filter((h) => h.hops < MAX_HOPS),
      edges,
      (h) => h.to,
      (e) => e.from,
      (h, e) => ({ from: h.from, to: e.to, hops: h.hops + 1 }),
    ),
  );

  // Fold hop facts into an ordered `Dict<Pair, HopStat>` using `field` lenses.
  const hopMap = hopFacts.fold(dict<Pair, HopStat>(byPair), (acc, h) => {
    const key: Pair = { from: h.from, to: h.to };
    const nextStat = match(acc.get(key), {
      none: () => ({ minHops: h.hops, maxHops: h.hops, paths: 1 }),
      some: (cur) => {
        const s1 = h.hops < cur.value.minHops ? field(cur.value, (x) => x.minHops).set(h.hops) : cur.value;
        const s2 = h.hops > s1.maxHops ? field(s1, (x) => x.maxHops).set(h.hops) : s1;
        return field(s2, (x) => x.paths).update((c) => c + 1);
      },
    });
    return acc.set(key, nextStat);
  });

  const minHopSum = hopMap.fold(0, (acc, _, st) => acc + st.minHops);
  return {
    p,
    edgeCount: edges.len(),
    reachCount: reach.len(),
    cycleNodes,
    hopPairs: hopMap.size(),
    minHopSum,
    weightSum,
  };
};

// Validate graph invariants with `validate` applicative (collects every failure).
const validateSummary = (s: PerturbSummary): Result<Int, List<InvErr>> =>
  validate({
    edges: s.edgeCount >= 180 ? ok(s.edgeCount) : err<InvErr>({ tag: "tooFewEdges" }),
    reach: s.reachCount >= s.edgeCount ? ok(s.reachCount) : err<InvErr>({ tag: "reachUnderEdges" }),
    cycles: s.cycleNodes >= 12 ? ok(s.cycleNodes) : err<InvErr>({ tag: "noCycles" }),
    hops: s.hopPairs > 0 && s.minHopSum >= s.hopPairs ? ok(s.minHopSum) : err<InvErr>({ tag: "badHops" }),
  }).map((v) => v.edges + v.reach + v.cycles + v.hops);

// Typed Logic Programming: 16-node service call-graph rules for 40 constraint/unification queries.
const svcEdge = (u: Term<Int>, v: Term<Int>, tier: Term<string>, cost: Term<Int>): Goal => anyOf(
  allOf(same(u, num(0)), same(v, num(4)), same(tier, known(strSchema, "core")), same(cost, num(3))),
  allOf(same(u, num(0)), same(v, num(5)), same(tier, known(strSchema, "edge")), same(cost, num(5))),
  allOf(same(u, num(1)), same(v, num(4)), same(tier, known(strSchema, "core")), same(cost, num(4))),
  allOf(same(u, num(1)), same(v, num(6)), same(tier, known(strSchema, "edge")), same(cost, num(2))),
  allOf(same(u, num(2)), same(v, num(5)), same(tier, known(strSchema, "core")), same(cost, num(6))),
  allOf(same(u, num(2)), same(v, num(7)), same(tier, known(strSchema, "data")), same(cost, num(3))),
  allOf(same(u, num(3)), same(v, num(6)), same(tier, known(strSchema, "data")), same(cost, num(4))),
  allOf(same(u, num(3)), same(v, num(7)), same(tier, known(strSchema, "edge")), same(cost, num(5))),
  allOf(same(u, num(4)), same(v, num(8)), same(tier, known(strSchema, "core")), same(cost, num(2))),
  allOf(same(u, num(4)), same(v, num(9)), same(tier, known(strSchema, "data")), same(cost, num(6))),
  allOf(same(u, num(5)), same(v, num(9)), same(tier, known(strSchema, "edge")), same(cost, num(3))),
  allOf(same(u, num(5)), same(v, num(10)), same(tier, known(strSchema, "core")), same(cost, num(4))),
  allOf(same(u, num(6)), same(v, num(10)), same(tier, known(strSchema, "edge")), same(cost, num(5))),
  allOf(same(u, num(6)), same(v, num(11)), same(tier, known(strSchema, "data")), same(cost, num(2))),
  allOf(same(u, num(7)), same(v, num(11)), same(tier, known(strSchema, "data")), same(cost, num(3))),
  allOf(same(u, num(7)), same(v, num(8)), same(tier, known(strSchema, "edge")), same(cost, num(4))),
  allOf(same(u, num(8)), same(v, num(12)), same(tier, known(strSchema, "core")), same(cost, num(3))),
  allOf(same(u, num(8)), same(v, num(13)), same(tier, known(strSchema, "data")), same(cost, num(4))),
  allOf(same(u, num(9)), same(v, num(13)), same(tier, known(strSchema, "edge")), same(cost, num(2))),
  allOf(same(u, num(9)), same(v, num(14)), same(tier, known(strSchema, "core")), same(cost, num(3))),
  allOf(same(u, num(10)), same(v, num(14)), same(tier, known(strSchema, "core")), same(cost, num(5))),
  allOf(same(u, num(10)), same(v, num(15)), same(tier, known(strSchema, "edge")), same(cost, num(3))),
  allOf(same(u, num(11)), same(v, num(15)), same(tier, known(strSchema, "data")), same(cost, num(4))),
  allOf(same(u, num(11)), same(v, num(12)), same(tier, known(strSchema, "core")), same(cost, num(2))),
);

const runLogicQuery = (q: Int): { readonly count: Int; readonly digest: Int } => {
  const startNode = q % 4;
  const maxLeg1 = 3 + (q % 4);
  const maxLeg2 = 3 + ((q / 4) % 4);
  const maxLeg3 = 3 + ((q / 8) % 3);
  const wantTier: string = q % 3 === 0 ? "core" : q % 3 === 1 ? "edge" : "data";
  const res = solve(routeSchema, 40, 200000, (plan) => anyOf(
    fresh<Int>((mid) =>
      fresh<Int>((dst) =>
        fresh<string>((t1) =>
          fresh<string>((t2) =>
            fresh<Int>((c1) =>
              fresh<Int>((c2) =>
                allOf(
                  svcEdge(known(intSchema, startNode), mid, t1, c1),
                  holds(c1, intSchema, (x) => x <= maxLeg1),
                  svcEdge(mid, dst, t2, c2),
                  holds(c2, intSchema, (x) => x <= maxLeg2),
                  anyOf(same(t1, known(strSchema, wantTier)), same(t2, known(strSchema, wantTier))),
                  same(plan, fields<RoutePlan>({
                    tag: word("twoHop"),
                    src: known(intSchema, startNode),
                    mid,
                    dst,
                    tier: t2,
                    cost: c2,
                  })),
                  holds(plan, routeSchema, (r) => match(r, {
                    twoHop: (tw) => tw.src !== tw.dst && tw.mid !== tw.dst,
                    threeHop: () => false,
                  })),
                ),
              ),
            ),
          ),
        ),
      ),
    ),
    fresh<Int>((mid1) =>
      fresh<Int>((mid2) =>
        fresh<Int>((dst) =>
          fresh<string>((t1) =>
            fresh<string>((t2) =>
              fresh<string>((t3) =>
                fresh<Int>((c1) =>
                  fresh<Int>((c2) =>
                    fresh<Int>((c3) =>
                      allOf(
                        svcEdge(known(intSchema, startNode), mid1, t1, c1),
                        holds(c1, intSchema, (x) => x <= maxLeg1),
                        svcEdge(mid1, mid2, t2, c2),
                        holds(c2, intSchema, (x) => x <= maxLeg2),
                        svcEdge(mid2, dst, t3, c3),
                        holds(c3, intSchema, (x) => x <= maxLeg3),
                        anyOf(same(t1, known(strSchema, wantTier)), same(t3, known(strSchema, wantTier))),
                        same(plan, fields<RoutePlan>({
                          tag: word("threeHop"),
                          src: known(intSchema, startNode),
                          mid1,
                          mid2,
                          dst,
                          tier: t3,
                          cost: c3,
                        })),
                        holds(plan, routeSchema, (r) => match(r, {
                          twoHop: () => false,
                          threeHop: (th) => th.src !== th.dst && th.mid1 !== th.mid2,
                        })),
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    ),
  ));
  const routes = match(res, { ok: (r) => r.value.sortBy(byRoute), err: (e) => e.error.sortBy(byRoute) });
  const digest = routes.fold(0, (acc, r) => acc + match(r, {
    twoHop: (tw) => tw.src * 3 + tw.mid * 7 + tw.dst * 13 + tw.cost * 19 + tw.tier.length(),
    threeHop: (th) => th.src * 5 + th.mid1 * 11 + th.mid2 * 17 + th.dst * 23 + th.cost * 29 + th.tier.length(),
  }));
  return { count: routes.len(), digest };
};

const runAll = (): string => {
  const base = buildBaseEdges();
  const summaries = range(0, 10).map((p) => analyzePerturbation(base, p));
  const sortedSummaries = summaries.sortBy(bySummary);

  const validResults = sortedSummaries.map(validateSummary);
  const validCount = validResults.count((r) => match(r, { ok: () => true, err: () => false }));
  const validCheckSum = validResults.fold(0, (acc, r) =>
    acc + match(r, { ok: (v) => v.value, err: (e) => e.error.len() }),
  );

  // Also test a deliberately broken summary to exercise multi-error accumulation in `validate`.
  const badCheck = validateSummary({
    p: 99, edgeCount: 10, reachCount: 5, cycleNodes: 0, hopPairs: 0, minHopSum: 0, weightSum: 0,
  });
  const badErrCount = match(badCheck, { ok: () => 0, err: (e) => e.error.len() });

  // Run 40 constraint/unification queries via `solve`.
  const queryResults = range(0, 40).map(runLogicQuery);
  const totalSolutions = queryResults.map((q) => q.count).sum();
  const totalQueryDigest = queryResults.map((q) => q.digest).sum();

  const totalReach = summaries.map((s) => s.reachCount).sum();
  const totalCycles = summaries.map((s) => s.cycleNodes).sum();
  const totalHopPairs = summaries.map((s) => s.hopPairs).sum();
  const totalMinHops = summaries.map((s) => s.minHopSum).sum();
  const firstShown = match(sortedSummaries.get(0), { some: (s) => bySummary.show(s.value), none: () => "none" });
  const lastShown = match(sortedSummaries.last(), { some: (s) => bySummary.show(s.value), none: () => "none" });

  return `datalog perturbations=10 reach=${totalReach.show()} cycles=${totalCycles.show()} hopPairs=${totalHopPairs.show()} minHopSum=${totalMinHops.show()}\n`
    + `logic queries=40 solutions=${totalSolutions.show()} digest=${totalQueryDigest.show()}\n`
    + `validate ok=${validCount.show()}/10 sum=${validCheckSum.show()} badErrs=${badErrCount.show()}\n`
    + `first=${firstShown}\n`
    + `last=${lastShown}`;
};

export const main: Main = runAll();
