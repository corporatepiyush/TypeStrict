// 3D Cube Rotation (JetStream 3 / SunSpider 3d-cube): 4x4 matrix transforms,
// X/Y/Z rotation matrices, face normal calculation, back-face hidden-surface
// culling, and Bresenham edge line rasterization across cube sizes 20..160.

type Vec4 = { x: number; y: number; z: number; w: number };
type Mat4 = { r0: Vec4; r1: Vec4; r2: Vec4; r3: Vec4 };
type DrawState = { line: List<boolean>; lastPx: Int; pxAcc: number };
type CubeRun = { sum: number; totalPx: Int; pxAcc: number };

const pi = 3.141592653589793;

const v4 = (x: number, y: number, z: number, w: number): Vec4 => ({ x: x, y: y, z: z, w: w });

const identity: Mat4 = {
  r0: v4(1.0, 0.0, 0.0, 0.0),
  r1: v4(0.0, 1.0, 0.0, 0.0),
  r2: v4(0.0, 0.0, 1.0, 0.0),
  r3: v4(0.0, 0.0, 0.0, 1.0),
};

const calcCross = (a: Vec4, b: Vec4): Vec4 =>
  v4(a.y * b.z - a.z * b.y, a.z * b.x - a.x * b.z, a.x * b.y - a.y * b.x, 0.0);

const calcNormal = (v0: Vec4, v1: Vec4, v2: Vec4): Vec4 => {
  const a = v4(v0.x - v1.x, v0.y - v1.y, v0.z - v1.z, 0.0);
  const b = v4(v2.x - v1.x, v2.y - v1.y, v2.z - v1.z, 0.0);
  const c = calcCross(a, b);
  const length = (c.x * c.x + c.y * c.y + c.z * c.z).sqrt();
  return v4(c.x / length, c.y / length, c.z / length, 1.0);
};

const mMultiRow = (r: Vec4, m2: Mat4): Vec4 => v4(
  r.x * m2.r0.x + r.y * m2.r1.x + r.z * m2.r2.x + r.w * m2.r3.x,
  r.x * m2.r0.y + r.y * m2.r1.y + r.z * m2.r2.y + r.w * m2.r3.y,
  r.x * m2.r0.z + r.y * m2.r1.z + r.z * m2.r2.z + r.w * m2.r3.z,
  r.x * m2.r0.w + r.y * m2.r1.w + r.z * m2.r2.w + r.w * m2.r3.w,
);

const mMulti = (m1: Mat4, m2: Mat4): Mat4 => ({
  r0: mMultiRow(m1.r0, m2),
  r1: mMultiRow(m1.r1, m2),
  r2: mMultiRow(m1.r2, m2),
  r3: mMultiRow(m1.r3, m2),
});

const vMulti = (m: Mat4, v: Vec4): Vec4 => v4(
  m.r0.x * v.x + m.r0.y * v.y + m.r0.z * v.z + m.r0.w * v.w,
  m.r1.x * v.x + m.r1.y * v.y + m.r1.z * v.z + m.r1.w * v.w,
  m.r2.x * v.x + m.r2.y * v.y + m.r2.z * v.z + m.r2.w * v.w,
  m.r3.x * v.x + m.r3.y * v.y + m.r3.z * v.z + m.r3.w * v.w,
);

const vMulti2 = (m: Mat4, v: Vec4): Vec4 => v4(
  m.r0.x * v.x + m.r0.y * v.y + m.r0.z * v.z,
  m.r1.x * v.x + m.r1.y * v.y + m.r1.z * v.z,
  m.r2.x * v.x + m.r2.y * v.y + m.r2.z * v.z,
  0.0,
);

const translate = (m: Mat4, dx: number, dy: number, dz: number): Mat4 =>
  mMulti({
    r0: v4(1.0, 0.0, 0.0, dx),
    r1: v4(0.0, 1.0, 0.0, dy),
    r2: v4(0.0, 0.0, 1.0, dz),
    r3: v4(0.0, 0.0, 0.0, 1.0),
  }, m);

const rotateX = (m: Mat4, phi: number): Mat4 => {
  const a = phi * pi / 180.0;
  const c = a.cos();
  const s = a.sin();
  return mMulti({
    r0: v4(1.0, 0.0, 0.0, 0.0),
    r1: v4(0.0, c, 0.0 - s, 0.0),
    r2: v4(0.0, s, c, 0.0),
    r3: v4(0.0, 0.0, 0.0, 1.0),
  }, m);
};

const rotateY = (m: Mat4, phi: number): Mat4 => {
  const a = phi * pi / 180.0;
  const c = a.cos();
  const s = a.sin();
  return mMulti({
    r0: v4(c, 0.0, s, 0.0),
    r1: v4(0.0, 1.0, 0.0, 0.0),
    r2: v4(0.0 - s, 0.0, c, 0.0),
    r3: v4(0.0, 0.0, 0.0, 1.0),
  }, m);
};

const rotateZ = (m: Mat4, phi: number): Mat4 => {
  const a = phi * pi / 180.0;
  const c = a.cos();
  const s = a.sin();
  return mMulti({
    r0: v4(c, 0.0 - s, 0.0, 0.0),
    r1: v4(s, c, 0.0, 0.0),
    r2: v4(0.0, 0.0, 1.0, 0.0),
    r3: v4(0.0, 0.0, 0.0, 1.0),
  }, m);
};

const lineLoop = (
  i: Int,
  numPix: Int,
  num: number,
  numAdd: number,
  den: number,
  x: number,
  y: number,
  incX1: number,
  incY1: number,
  incX2: number,
  incY2: number,
): number => {
  const nextNum = num + numAdd;
  const step = nextNum >= den;
  const adjNum = step ? nextNum - den : nextNum;
  const nextX = (step ? x + incX1 : x) + incX2;
  const nextY = (step ? y + incY1 : y) + incY2;
  return i >= numPix
    ? x + y
    : lineLoop(i + 1, numPix, adjNum, numAdd, den, nextX, nextY, incX1, incY1, incX2, incY2);
};

const drawLine = (ds: DrawState, from: Vec4, to: Vec4): DrawState => {
  const x1 = from.x;
  const x2 = to.x;
  const y1 = from.y;
  const y2 = to.y;
  const dx = (x2 - x1).abs();
  const dy = (y2 - y1).abs();
  const sx = x2 >= x1 ? 1.0 : -1.0;
  const sy = y2 >= y1 ? 1.0 : -1.0;
  const xMajor = dx >= dy;
  const incX1 = xMajor ? 0.0 : sx;
  const incY1 = xMajor ? sy : 0.0;
  const incX2 = xMajor ? sx : 0.0;
  const incY2 = xMajor ? 0.0 : sy;
  const den = xMajor ? dx : dy;
  const num = den / 2.0;
  const numAdd = xMajor ? dy : dx;
  const numPixF = ds.lastPx.toFloat() + (xMajor ? dx : dy);
  const numPix = numPixF.round().toInt().orElse(0);
  const endXY = lineLoop(ds.lastPx, numPix, num, numAdd, den, x1, y1, incX1, incY1, incX2, incY2);
  return { line: ds.line, lastPx: numPix, pxAcc: ds.pxAcc + endXY };
};

const drawEdge = (ds: DrawState, q: List<Vec4>, edgeIdx: Int, a: Int, b: Int): DrawState => {
  const drawn = ds.line.at(edgeIdx);
  return drawn
    ? ds
    : (() => {
        const next = drawLine(ds, q.at(a), q.at(b));
        return { line: next.line.set(edgeIdx, true), lastPx: next.lastPx, pxAcc: next.pxAcc };
      })();
};

const drawFace = (
  ds: DrawState,
  q: List<Vec4>,
  visible: boolean,
  e0: Int, a0: Int, b0: Int,
  e1: Int, a1: Int, b1: Int,
  e2: Int, a2: Int, b2: Int,
  e3: Int, a3: Int, b3: Int,
): DrawState => {
  return visible
    ? drawEdge(drawEdge(drawEdge(drawEdge(ds, q, e0, a0, b0), q, e1, a1, b1), q, e2, a2, b2), q, e3, a3, b3)
    : ds;
};

const drawQube = (q: List<Vec4>, normals: List<Vec4>, mQube: Mat4): { px: Int; acc: number } => {
  const n0 = vMulti2(mQube, normals.at(0));
  const n1 = vMulti2(mQube, normals.at(1));
  const n2 = vMulti2(mQube, normals.at(2));
  const n3 = vMulti2(mQube, normals.at(3));
  const n4 = vMulti2(mQube, normals.at(4));
  const n5 = vMulti2(mQube, normals.at(5));
  const start: DrawState = { line: filled(12, false), lastPx: 0, pxAcc: 0.0 };
  const s0 = drawFace(start, q, n0.z < 0.0, 0, 0, 1, 1, 1, 2, 2, 2, 3, 3, 3, 0);
  const s1 = drawFace(s0, q, n1.z < 0.0, 2, 3, 2, 9, 2, 6, 6, 6, 7, 10, 7, 3);
  const s2 = drawFace(s1, q, n2.z < 0.0, 4, 4, 5, 5, 5, 6, 6, 6, 7, 7, 7, 4);
  const s3 = drawFace(s2, q, n3.z < 0.0, 4, 4, 5, 8, 5, 1, 0, 1, 0, 11, 0, 4);
  const s4 = drawFace(s3, q, n4.z < 0.0, 11, 4, 0, 3, 0, 3, 10, 3, 7, 7, 7, 4);
  const s5 = drawFace(s4, q, n5.z < 0.0, 8, 1, 5, 5, 5, 6, 9, 6, 2, 1, 2, 1);
  return { px: s5.lastPx, acc: s5.pxAcc };
};

const transformVertices = (q: List<Vec4>, m: Mat4, i: Int): List<Vec4> =>
  i < 0 ? q : transformVertices(q.set(i, vMulti(m, q.at(i))), m, i - 1);

const rotateLoop = (
  q: List<Vec4>,
  normals: List<Vec4>,
  mQube: Mat4,
  loopCount: Int,
  loopMax: Int,
  totalPx: Int,
  pxAcc: number,
): CubeRun => {
  const c = q.at(8);
  const m1 = translate(identity, 0.0 - c.x, 0.0 - c.y, 0.0 - c.z);
  const m2 = rotateX(m1, 1.0);
  const m3 = rotateY(m2, 3.0);
  const m4 = rotateZ(m3, 5.0);
  const mTrans = translate(m4, c.x, c.y, c.z);
  const nextMQube = mMulti(mTrans, mQube);
  const nextQ = transformVertices(q, mTrans, 8);
  const drawn = drawQube(nextQ, normals, nextMQube);
  return loopCount > loopMax
    ? {
        sum: q.fold(0.0, (acc, v) => acc + v.x + v.y + v.z + v.w),
        totalPx: totalPx,
        pxAcc: pxAcc,
      }
    : rotateLoop(nextQ, normals, nextMQube, loopCount + 1, loopMax, totalPx + drawn.px, pxAcc + drawn.acc);
};

const initCube = (cubeSize: Int): CubeRun => {
  const s = cubeSize.toFloat();
  const ns = 0.0 - s;
  const q0 = list(
    v4(ns, ns, s, 1.0),
    v4(ns, s, s, 1.0),
    v4(s, s, s, 1.0),
    v4(s, ns, s, 1.0),
    v4(ns, ns, ns, 1.0),
    v4(ns, s, ns, 1.0),
    v4(s, s, ns, 1.0),
    v4(s, ns, ns, 1.0),
    v4(0.0, 0.0, 0.0, 1.0),
  );
  const normals = list(
    calcNormal(q0.at(0), q0.at(1), q0.at(2)),
    calcNormal(q0.at(3), q0.at(2), q0.at(6)),
    calcNormal(q0.at(7), q0.at(6), q0.at(5)),
    calcNormal(q0.at(4), q0.at(5), q0.at(1)),
    calcNormal(q0.at(4), q0.at(0), q0.at(3)),
    calcNormal(q0.at(1), q0.at(5), q0.at(6)),
  );
  const mTrans = translate(identity, 150.0, 150.0, 20.0);
  const mQube = mMulti(mTrans, identity);
  const q1 = transformVertices(q0, mTrans, 8);
  const first = drawQube(q1, normals, mQube);
  return rotateLoop(q1, normals, mQube, 0, 50, first.px, first.acc);
};

const runSizes = (size: Int, sumAcc: number, pxTotal: Int, lineAcc: number): CubeRun => {
  const r = initCube(size);
  return size > 160
    ? { sum: sumAcc, totalPx: pxTotal, pxAcc: lineAcc }
    : runSizes(size * 2, sumAcc + r.sum, pxTotal + r.totalPx, lineAcc + r.pxAcc);
};

const runIters = (n: Int, sumAcc: number, pxTotal: Int, lineAcc: number): CubeRun => {
  const r = runSizes(20, 0.0, 0, 0.0);
  return n <= 0
    ? { sum: sumAcc, totalPx: pxTotal, pxAcc: lineAcc }
    : runIters(n - 1, sumAcc + r.sum, pxTotal + r.totalPx, lineAcc + r.pxAcc);
};

const run = (): string => {
  const res = runIters(120, 0.0, 0, 0.0);
  return `${res.sum.toFixed(6)} ${res.totalPx.show()} ${res.pxAcc.toFixed(4)}`;
};

export const main: Main = run();
