// Real-time 3D Aircraft Collision Detector (JetStream 3 / CDjs):
// Vector2D, Vector3D, Motion (quadratic 4D closest-approach intersection),
// reduceCollisionSet (2D voxel grid hashing into ordered Dict trees),
// Simulator (aircraft trajectories), and CollisionDetector across frames.

type Vec2 = { x: number; y: number };
type Vec3 = { x: number; y: number; z: number };
type Aircraft = { callsign: string; position: Vec3 };
type Motion = { callsign: string; posOne: Vec3; posTwo: Vec3 };
type Collision = { aircraftA: string; aircraftB: string; position: Vec3 };

const minX = 0.0;
const minY = 0.0;
const maxX = 1000.0;
const maxY = 1000.0;
const minZ = 0.0;
const maxZ = 10.0;
const proximityRadius = 1.0;
const goodVoxelSize = proximityRadius * 2.0;

const v2 = (x: number, y: number): Vec2 => ({ x: x, y: y });
const v2Plus = (a: Vec2, b: Vec2): Vec2 => v2(a.x + b.x, a.y + b.y);
const v2Minus = (a: Vec2, b: Vec2): Vec2 => v2(a.x - b.x, a.y - b.y);

const compareNum = (a: number, b: number): Ordering =>
  a < b ? { tag: "less" } : a > b ? { tag: "greater" } : { tag: "equal" };

const vec2Ord: Ord<Vec2> = {
  equals: (a, b) => a.x === b.x && a.y === b.y,
  compare: (a, b) => a.x === b.x ? compareNum(a.y, b.y) : compareNum(a.x, b.x),
};

const v3 = (x: number, y: number, z: number): Vec3 => ({ x: x, y: y, z: z });
const v3Plus = (a: Vec3, b: Vec3): Vec3 => v3(a.x + b.x, a.y + b.y, a.z + b.z);
const v3Minus = (a: Vec3, b: Vec3): Vec3 => v3(a.x - b.x, a.y - b.y, a.z - b.z);
const v3Dot = (a: Vec3, b: Vec3): number => a.x * b.x + a.y * b.y + a.z * b.z;
const v3SqMag = (a: Vec3): number => v3Dot(a, a);
const v3Mag = (a: Vec3): number => v3SqMag(a).sqrt();
const v3Times = (a: Vec3, k: number): Vec3 => v3(a.x * k, a.y * k, a.z * k);

const motionDelta = (m: Motion): Vec3 => v3Minus(m.posTwo, m.posOne);

const findIntersection = (m1: Motion, m2: Motion): Option<Vec3> => {
  const init1 = m1.posOne;
  const init2 = m2.posOne;
  const vec1 = motionDelta(m1);
  const vec2 = motionDelta(m2);
  const a = v3SqMag(v3Minus(vec2, vec1));
  return a !== 0.0
    ? (() => {
        const b = 2.0 * v3Dot(v3Minus(init1, init2), v3Minus(vec1, vec2));
        const c = (0.0 - proximityRadius * proximityRadius) + v3SqMag(v3Minus(init2, init1));
        const discr = b * b - 4.0 * a * c;
        return discr < 0.0
          ? none()
          : (() => {
              const root = discr.sqrt();
              const v1 = (0.0 - b - root) / (2.0 * a);
              const v2t = (0.0 - b + root) / (2.0 * a);
              const validTime = v1 <= v2t && (
                (v1 <= 1.0 && 1.0 <= v2t) ||
                (v1 <= 0.0 && 0.0 <= v2t) ||
                (0.0 <= v1 && v2t <= 1.0)
              );
              return validTime
                ? (() => {
                    const t = v1 <= 0.0 ? 0.0 : v1;
                    const res1 = v3Plus(init1, v3Times(vec1, t));
                    const res2 = v3Plus(init2, v3Times(vec2, t));
                    const res = v3Times(v3Plus(res1, res2), 0.5);
                    return res.x >= minX && res.x <= maxX &&
                      res.y >= minY && res.y <= maxY &&
                      res.z >= minZ && res.z <= maxZ
                      ? some(res)
                      : none();
                  })()
                : none();
            })();
      })()
    : (() => {
        const dist = v3Mag(v3Minus(init2, init1));
        return dist <= proximityRadius ? some(v3Times(v3Plus(init1, init2), 0.5)) : none();
      })();
};

const horizontal: Vec2 = v2(goodVoxelSize, 0.0);
const vertical: Vec2 = v2(0.0, goodVoxelSize);

const voxelHash = (position: Vec3): Vec2 => {
  const xDiv = (position.x / goodVoxelSize).toInt().orElse(0);
  const yDiv = (position.y / goodVoxelSize).toInt().orElse(0);
  const rx = goodVoxelSize * xDiv.toFloat() - (position.x < 0.0 ? goodVoxelSize : 0.0);
  const ry = goodVoxelSize * yDiv.toFloat() - (position.y < 0.0 ? goodVoxelSize : 0.0);
  return v2(rx, ry);
};

const isInVoxel = (voxel: Vec2, motion: Motion): boolean => {
  const inBounds = voxel.x <= maxX && voxel.x >= minX && voxel.y <= maxY && voxel.y >= minY;
  return !inBounds
    ? false
    : (() => {
        const init = motion.posOne;
        const fin = motion.posTwo;
        const vs = goodVoxelSize;
        const r = proximityRadius / 2.0;
        const vx = voxel.x;
        const x0 = init.x;
        const xv = fin.x - init.x;
        const vy = voxel.y;
        const y0 = init.y;
        const yv = fin.y - init.y;

        const rawLowX = xv === 0.0 ? 0.0 : (vx - r - x0) / xv;
        const rawHighX = xv === 0.0 ? 0.0 : (vx + vs + r - x0) / xv;
        const lowX = xv < 0.0 ? rawHighX : rawLowX;
        const highX = xv < 0.0 ? rawLowX : rawHighX;

        const rawLowY = yv === 0.0 ? 0.0 : (vy - r - y0) / yv;
        const rawHighY = yv === 0.0 ? 0.0 : (vy + vs + r - y0) / yv;
        const lowY = yv < 0.0 ? rawHighY : rawLowY;
        const highY = yv < 0.0 ? rawLowY : rawHighY;

        const inX = xv === 0.0
          ? (vx <= x0 + r && x0 - r <= vx + vs)
          : ((lowX <= 1.0 && 1.0 <= highX) || (lowX <= 0.0 && 0.0 <= highX) || (0.0 <= lowX && highX <= 1.0));
        const inY = yv === 0.0
          ? (vy <= y0 + r && y0 - r <= vy + vs)
          : ((lowY <= 1.0 && 1.0 <= highY) || (lowY <= 0.0 && 0.0 <= highY) || (0.0 <= lowY && highY <= 1.0));
        const overlap = xv === 0.0 || yv === 0.0 ||
          (lowY <= highX && highX <= highY) ||
          (lowY <= lowX && lowX <= highY) ||
          (lowX <= lowY && highY <= highX);
        return inX && inY && overlap;
      })();
};

type VoxelState = { voxelMap: Dict<Vec2, List<Motion>>; seen: Dict<Vec2, boolean> };

const floodVoxel = (st: VoxelState, motion: Motion, nextVoxel: Vec2): VoxelState => {
  return !isInVoxel(nextVoxel, motion)
    ? st
    : st.seen.get(nextVoxel).orElse(false)
      ? st
      : (() => {
          const seen1 = st.seen.set(nextVoxel, true);
          const bucket = st.voxelMap.get(nextVoxel).orElse(list<Motion>()).append(motion);
          const map1 = st.voxelMap.set(nextVoxel, bucket);
          const s0: VoxelState = { voxelMap: map1, seen: seen1 };
          const s1 = floodVoxel(s0, motion, v2Minus(nextVoxel, horizontal));
          const s2 = floodVoxel(s1, motion, v2Plus(nextVoxel, horizontal));
          const s3 = floodVoxel(s2, motion, v2Minus(nextVoxel, vertical));
          const s4 = floodVoxel(s3, motion, v2Plus(nextVoxel, vertical));
          const s5 = floodVoxel(s4, motion, v2Minus(v2Minus(nextVoxel, horizontal), vertical));
          const s6 = floodVoxel(s5, motion, v2Plus(v2Minus(nextVoxel, horizontal), vertical));
          const s7 = floodVoxel(s6, motion, v2Minus(v2Plus(nextVoxel, horizontal), vertical));
          return floodVoxel(s7, motion, v2Plus(v2Plus(nextVoxel, horizontal), vertical));
        })();
};

const drawMotions = (
  voxelMap: Dict<Vec2, List<Motion>>,
  motions: List<Motion>,
  i: Int,
): Dict<Vec2, List<Motion>> =>
  match(motions.get(i), {
    none: () => voxelMap,
    some: (found) => {
      const m = found.value;
      const res = floodVoxel({ voxelMap: voxelMap, seen: dict<Vec2, boolean>(vec2Ord) }, m, voxelHash(m.posOne));
      return drawMotions(res.voxelMap, motions, i + 1);
    },
  });

const reduceCollisionSet = (motions: List<Motion>): List<List<Motion>> => {
  const voxelMap = drawMotions(dict<Vec2, List<Motion>>(vec2Ord), motions, 0);
  return voxelMap.fold(list<List<Motion>>(), (acc, _k, bucket) =>
    bucket.len() > 1 ? acc.append(bucket) : acc);
};

const checkPairs = (
  reduced: List<Motion>,
  i: Int,
  j: Int,
  acc: List<Collision>,
): List<Collision> => {
  const n = reduced.len();
  return i >= n
    ? acc
    : j >= n
      ? checkPairs(reduced, i + 1, i + 2, acc)
      : (() => {
          const m1 = reduced.at(i);
          const m2 = reduced.at(j);
          const nextAcc = match(findIntersection(m1, m2), {
            none: () => acc,
            some: (pos) => acc.append({ aircraftA: m1.callsign, aircraftB: m2.callsign, position: pos.value }),
          });
          return checkPairs(reduced, i, j + 1, nextAcc);
        })();
};

const checkAllReduced = (
  allReduced: List<List<Motion>>,
  idx: Int,
  acc: List<Collision>,
): List<Collision> =>
  match(allReduced.get(idx), {
    none: () => acc,
    some: (bucket) => checkAllReduced(allReduced, idx + 1, checkPairs(bucket.value, 0, 1, acc)),
  });

type FrameBuild = {
  state: Dict<string, Vec3>;
  seen: Dict<string, boolean>;
  motions: List<Motion>;
};

const ingestFrame = (
  frame: List<Aircraft>,
  i: Int,
  state: Dict<string, Vec3>,
  seen: Dict<string, boolean>,
  motions: List<Motion>,
): FrameBuild =>
  match(frame.get(i), {
    none: () => ({ state: state, seen: seen, motions: motions }),
    some: (found) => {
      const ac = found.value;
      const oldPos = state.get(ac.callsign).orElse(ac.position);
      const nextState = state.set(ac.callsign, ac.position);
      const nextSeen = seen.set(ac.callsign, true);
      const nextMotions = motions.append({ callsign: ac.callsign, posOne: oldPos, posTwo: ac.position });
      return ingestFrame(frame, i + 1, nextState, nextSeen, nextMotions);
    },
  });

type FrameResult = {
  state: Dict<string, Vec3>;
  collisions: List<Collision>;
};

const handleNewFrame = (state: Dict<string, Vec3>, frame: List<Aircraft>): FrameResult => {
  const built = ingestFrame(frame, 0, state, dict<string, boolean>(), list<Motion>());
  const prunedState = built.state.fold(built.state, (st, cs, _pos) =>
    built.seen.get(cs).orElse(false) ? st : st.remove(cs));
  const allReduced = reduceCollisionSet(built.motions);
  const collisions = checkAllReduced(allReduced, 0, list<Collision>());
  return { state: prunedState, collisions: collisions };
};

const makeCallsigns = (n: Natural): List<string> =>
  generate(n, (i) => `foo${i.show()}`);

const simulateFrame = (
  callsigns: List<string>,
  time: number,
  i: Int,
  cosT: number,
  sinT: number,
  acc: List<Aircraft>,
): List<Aircraft> => {
  const n = callsigns.len();
  return i >= n
    ? acc
    : simulateFrame(
        callsigns,
        time,
        i + 2,
        cosT,
        sinT,
        acc
          .append({ callsign: callsigns.at(i), position: v3(time, cosT * 2.0 + i.toFloat() * 3.0, 10.0) })
          .append({ callsign: callsigns.at(i + 1), position: v3(time, sinT * 2.0 + i.toFloat() * 3.0, 10.0) }),
      );
};

type BenchAcc = { count: Int; sumX: number; sumY: number; sumZ: number };

const addCollisions = (cols: List<Collision>, acc: BenchAcc): BenchAcc =>
  cols.fold(acc, (a, c) => ({
    count: a.count + 1,
    sumX: a.sumX + c.position.x,
    sumY: a.sumY + c.position.y,
    sumZ: a.sumZ + c.position.z,
  }));

const runFrames = (
  callsigns: List<string>,
  state: Dict<string, Vec3>,
  frameIdx: Int,
  numFrames: Int,
  acc: BenchAcc,
): BenchAcc => {
  const time = frameIdx.toFloat() / 10.0;
  const frame = simulateFrame(callsigns, time, 0, time.cos(), time.sin(), list<Aircraft>());
  const res = handleNewFrame(state, frame);
  return frameIdx >= numFrames
    ? acc
    : runFrames(callsigns, res.state, frameIdx + 1, numFrames, addCollisions(res.collisions, acc));
};

const runReps = (
  callsigns: List<string>,
  reps: Int,
  acc: BenchAcc,
): BenchAcc =>
  reps <= 0
    ? acc
    : runReps(callsigns, reps - 1, runFrames(callsigns, dict<string, Vec3>(), 0, 18, acc));

const run = (): string => {
  const callsigns = makeCallsigns(1000);
  const res = runReps(callsigns, 4, { count: 0, sumX: 0.0, sumY: 0.0, sumZ: 0.0 });
  return `${res.count.show()} ${res.sumX.toFixed(6)} ${res.sumY.toFixed(6)} ${res.sumZ.toFixed(6)}`;
};

export const main: Main = run();
