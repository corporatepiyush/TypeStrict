// JavaScript twin for datalog_logic_types:
// 120-node layered call/dependency graph (with cycles + weights), Datalog semi-naive fixpoint
// transitive closure & bounded shortest-hop reachability across 10 graph perturbations,
// 40 backtracking constraint/unification queries, and applicative invariant validation.

const NODES = 120;
const LAYER_SIZE = 20;
const SPAN = 100;
const MAX_HOPS = 8;

const buildBaseEdges = () => {
  const edges = [];
  for (let u = 0; u < NODES - LAYER_SIZE; u++) {
    const v = u + LAYER_SIZE;
    edges.push({ from: u, to: v, weight: 1 + ((u * 7 + v * 3) % 17) });
  }
  for (let u = 0; u < NODES - LAYER_SIZE; u++) {
    const layer = Math.trunc(u / LAYER_SIZE);
    const slot = u % LAYER_SIZE;
    if ((layer + slot) % 4 !== 0) {
      const v = (layer + 1) * LAYER_SIZE + ((slot + 1 + (layer % 3)) % LAYER_SIZE);
      edges.push({ from: u, to: v, weight: 2 + ((u * 11 + v * 5) % 19) });
    }
  }
  for (let u = 0; u < NODES - LAYER_SIZE * 2; u += 2) {
    const layer = Math.trunc(u / LAYER_SIZE);
    const slot = u % LAYER_SIZE;
    const v = (layer + 2) * LAYER_SIZE + ((slot + 3) % LAYER_SIZE);
    edges.push({ from: u, to: v, weight: 3 + ((u * 13 + v * 7) % 19) });
  }
  for (let u = 0; u < NODES; u++) {
    const layer = Math.trunc(u / LAYER_SIZE);
    const slot = u % LAYER_SIZE;
    if (layer % 2 === 1 && slot % 5 < 3) {
      const groupBase = Math.trunc(slot / 5) * 5;
      const nextSlot = groupBase + ((slot % 5) + 1) % 3;
      const v = layer * LAYER_SIZE + nextSlot;
      edges.push({ from: u, to: v, weight: 3 + ((u * 5 + v * 2) % 11) });
    }
  }
  return edges;
};

const perturbEdges = (base, p) => {
  const out = new Array(base.length + 6);
  for (let idx = 0; idx < base.length; idx++) {
    const e = base[idx];
    const w = 1 + ((e.weight + p * 3 + idx) % 23);
    const to = idx % 19 === p % 19 ? (e.to + 1 + p) % NODES : e.to;
    out[idx] = { from: e.from, to, weight: w };
  }
  for (let k = 0; k < 6; k++) {
    const from = (p * 17 + k * 23) % SPAN;
    const to = from + LAYER_SIZE + ((p + k) % 3);
    out[base.length + k] = {
      from,
      to: to < NODES ? to : NODES - 1,
      weight: 4 + ((p * 7 + k * 5) % 13),
    };
  }
  return out;
};

const analyzePerturbation = (base, p) => {
  const edges = perturbEdges(base, p);
  let weightSum = 0;
  const adj = Array.from({ length: NODES }, () => []);
  for (const e of edges) {
    weightSum += e.weight;
    adj[e.from].push(e.to);
  }

  // 1. Full transitive closure via semi-naive fixpoint + joinOn.
  const reachSeen = new Uint8Array(NODES * NODES);
  let fresh = [];
  for (const e of edges) {
    const k = e.from * NODES + e.to;
    if (!reachSeen[k]) {
      reachSeen[k] = 1;
      fresh.push(k);
    }
  }
  let reachCount = fresh.length;
  let cycleNodes = 0;
  for (const k of fresh) {
    if (Math.trunc(k / NODES) === k % NODES) cycleNodes++;
  }
  while (fresh.length > 0) {
    const nextFresh = [];
    for (let i = 0; i < fresh.length; i++) {
      const k = fresh[i];
      const u = Math.trunc(k / NODES);
      const mid = k % NODES;
      const tos = adj[mid];
      for (let j = 0; j < tos.length; j++) {
        const nk = u * NODES + tos[j];
        if (!reachSeen[nk]) {
          reachSeen[nk] = 1;
          nextFresh.push(nk);
          reachCount++;
          if (u === tos[j]) cycleNodes++;
        }
      }
    }
    fresh = nextFresh;
  }

  // 2. Bounded shortest-hop reachability (1..MAX_HOPS) via semi-naive fixpoint + hop dict.
  const hopStride = NODES * NODES;
  const hopSeen = new Uint8Array(hopStride * (MAX_HOPS + 1));
  let freshHops = [];
  for (const e of edges) {
    const baseK = e.from * NODES + e.to;
    const hk = hopStride + baseK;
    if (!hopSeen[hk]) {
      hopSeen[hk] = 1;
      freshHops.push(hk);
    }
  }
  const minHops = new Int32Array(hopStride);
  const maxHops = new Int32Array(hopStride);
  const pathCount = new Int32Array(hopStride);
  const recordHop = (baseK, h) => {
    if (pathCount[baseK] === 0) {
      minHops[baseK] = h;
      maxHops[baseK] = h;
      pathCount[baseK] = 1;
    } else {
      if (h < minHops[baseK]) minHops[baseK] = h;
      if (h > maxHops[baseK]) maxHops[baseK] = h;
      pathCount[baseK]++;
    }
  };
  for (const hk of freshHops) recordHop(hk - hopStride, 1);

  while (freshHops.length > 0) {
    const nextHops = [];
    for (let i = 0; i < freshHops.length; i++) {
      const hk = freshHops[i];
      const h = Math.trunc(hk / hopStride);
      if (h >= MAX_HOPS) continue;
      const baseK = hk - h * hopStride;
      const u = Math.trunc(baseK / NODES);
      const mid = baseK % NODES;
      const tos = adj[mid];
      const nh = h + 1;
      const nhOff = nh * hopStride;
      for (let j = 0; j < tos.length; j++) {
        const nb = u * NODES + tos[j];
        const nhk = nhOff + nb;
        if (!hopSeen[nhk]) {
          hopSeen[nhk] = 1;
          nextHops.push(nhk);
          recordHop(nb, nh);
        }
      }
    }
    freshHops = nextHops;
  }

  let hopPairs = 0;
  let minHopSum = 0;
  for (let k = 0; k < hopStride; k++) {
    if (pathCount[k] > 0) {
      hopPairs++;
      minHopSum += minHops[k];
    }
  }

  return {
    p,
    edgeCount: edges.length,
    reachCount,
    cycleNodes,
    hopPairs,
    minHopSum,
    weightSum,
  };
};

const validateSummary = (s) => {
  const errs = [];
  if (!(s.edgeCount >= 180)) errs.push("tooFewEdges");
  if (!(s.reachCount >= s.edgeCount)) errs.push("reachUnderEdges");
  if (!(s.cycleNodes >= 12)) errs.push("noCycles");
  if (!(s.hopPairs > 0 && s.minHopSum >= s.hopPairs)) errs.push("badHops");
  return errs.length === 0
    ? { ok: true, value: s.edgeCount + s.reachCount + s.cycleNodes + s.minHopSum }
    : { ok: false, errors: errs };
};

const SVC_EDGES = [
  [0, 4, "core", 3], [0, 5, "edge", 5], [1, 4, "core", 4], [1, 6, "edge", 2],
  [2, 5, "core", 6], [2, 7, "data", 3], [3, 6, "data", 4], [3, 7, "edge", 5],
  [4, 8, "core", 2], [4, 9, "data", 6], [5, 9, "edge", 3], [5, 10, "core", 4],
  [6, 10, "edge", 5], [6, 11, "data", 2], [7, 11, "data", 3], [7, 8, "edge", 4],
  [8, 12, "core", 3], [8, 13, "data", 4], [9, 13, "edge", 2], [9, 14, "core", 3],
  [10, 14, "core", 5], [10, 15, "edge", 3], [11, 15, "data", 4], [11, 12, "core", 2],
];

const runLogicQuery = (q) => {
  const startNode = q % 4;
  const maxLeg1 = 3 + (q % 4);
  const maxLeg2 = 3 + (Math.trunc(q / 4) % 4);
  const maxLeg3 = 3 + (Math.trunc(q / 8) % 3);
  const wantTier = q % 3 === 0 ? "core" : q % 3 === 1 ? "edge" : "data";

  const routes = [];
  // Branch 1: twoHop routes
  for (const [u1, mid, t1, c1] of SVC_EDGES) {
    if (u1 !== startNode || c1 > maxLeg1) continue;
    for (const [u2, dst, t2, c2] of SVC_EDGES) {
      if (u2 !== mid || c2 > maxLeg2) continue;
      // anyOf(t1 === wantTier, t2 === wantTier)
      if (t1 === wantTier && startNode !== dst && mid !== dst) {
        routes.push({ tag: "twoHop", src: startNode, mid, dst, tier: t2, cost: c2 });
      }
      if (t2 === wantTier && startNode !== dst && mid !== dst) {
        routes.push({ tag: "twoHop", src: startNode, mid, dst, tier: t2, cost: c2 });
      }
    }
  }
  // Branch 2: threeHop routes
  for (const [u1, mid1, t1, c1] of SVC_EDGES) {
    if (u1 !== startNode || c1 > maxLeg1) continue;
    for (const [u2, mid2, _t2, c2] of SVC_EDGES) {
      if (u2 !== mid1 || c2 > maxLeg2) continue;
      for (const [u3, dst, t3, c3] of SVC_EDGES) {
        if (u3 !== mid2 || c3 > maxLeg3) continue;
        if (t1 === wantTier && startNode !== dst && mid1 !== mid2) {
          routes.push({ tag: "threeHop", src: startNode, mid1, mid2, dst, tier: t3, cost: c3 });
        }
        if (t3 === wantTier && startNode !== dst && mid1 !== mid2) {
          routes.push({ tag: "threeHop", src: startNode, mid1, mid2, dst, tier: t3, cost: c3 });
        }
      }
    }
  }

  const capped = routes.slice(0, 40);
  let digest = 0;
  for (const r of capped) {
    if (r.tag === "twoHop") {
      digest += r.src * 3 + r.mid * 7 + r.dst * 13 + r.cost * 19 + r.tier.length;
    } else {
      digest += r.src * 5 + r.mid1 * 11 + r.mid2 * 17 + r.dst * 23 + r.cost * 29 + r.tier.length;
    }
  }
  return { count: capped.length, digest };
};

const showSummary = (s) =>
  `{ p: ${s.p}, edgeCount: ${s.edgeCount}, reachCount: ${s.reachCount}, cycleNodes: ${s.cycleNodes}, hopPairs: ${s.hopPairs}, minHopSum: ${s.minHopSum}, weightSum: ${s.weightSum} }`;

const base = buildBaseEdges();
const summaries = [];
for (let p = 0; p < 10; p++) summaries.push(analyzePerturbation(base, p));
const sortedSummaries = summaries.slice().sort((a, b) => a.p - b.p);

let validCount = 0;
let validCheckSum = 0;
for (const s of sortedSummaries) {
  const r = validateSummary(s);
  if (r.ok) {
    validCount++;
    validCheckSum += r.value;
  } else {
    validCheckSum += r.errors.length;
  }
}

const badCheck = validateSummary({
  p: 99, edgeCount: 10, reachCount: 5, cycleNodes: 0, hopPairs: 0, minHopSum: 0, weightSum: 0,
});
const badErrCount = badCheck.ok ? 0 : badCheck.errors.length;

let totalSolutions = 0;
let totalQueryDigest = 0;
for (let q = 0; q < 40; q++) {
  const r = runLogicQuery(q);
  totalSolutions += r.count;
  totalQueryDigest += r.digest;
}

const totalReach = summaries.reduce((a, s) => a + s.reachCount, 0);
const totalCycles = summaries.reduce((a, s) => a + s.cycleNodes, 0);
const totalHopPairs = summaries.reduce((a, s) => a + s.hopPairs, 0);
const totalMinHops = summaries.reduce((a, s) => a + s.minHopSum, 0);

console.log(
  `datalog perturbations=10 reach=${totalReach} cycles=${totalCycles} hopPairs=${totalHopPairs} minHopSum=${totalMinHops}\n` +
  `logic queries=40 solutions=${totalSolutions} digest=${totalQueryDigest}\n` +
  `validate ok=${validCount}/10 sum=${validCheckSum} badErrs=${badErrCount}\n` +
  `first=${showSummary(sortedSummaries[0])}\n` +
  `last=${showSummary(sortedSummaries[sortedSummaries.length - 1])}`,
);
