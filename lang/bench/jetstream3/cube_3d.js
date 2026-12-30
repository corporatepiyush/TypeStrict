// 3D Cube Rotation (JetStream 3 / SunSpider 3d-cube) — Node.js twin.
"use strict";

const PI = 3.141592653589793;

const v4 = (x, y, z, w) => ({ x, y, z, w });

const IDENTITY = {
  r0: v4(1.0, 0.0, 0.0, 0.0),
  r1: v4(0.0, 1.0, 0.0, 0.0),
  r2: v4(0.0, 0.0, 1.0, 0.0),
  r3: v4(0.0, 0.0, 0.0, 1.0),
};

function calcCross(a, b) {
  return v4(a.y * b.z - a.z * b.y, a.z * b.x - a.x * b.z, a.x * b.y - a.y * b.x, 0.0);
}

function calcNormal(v0, v1, v2) {
  const a = v4(v0.x - v1.x, v0.y - v1.y, v0.z - v1.z, 0.0);
  const b = v4(v2.x - v1.x, v2.y - v1.y, v2.z - v1.z, 0.0);
  const c = calcCross(a, b);
  const length = Math.sqrt(c.x * c.x + c.y * c.y + c.z * c.z);
  return v4(c.x / length, c.y / length, c.z / length, 1.0);
}

function mMultiRow(r, m2) {
  return v4(
    r.x * m2.r0.x + r.y * m2.r1.x + r.z * m2.r2.x + r.w * m2.r3.x,
    r.x * m2.r0.y + r.y * m2.r1.y + r.z * m2.r2.y + r.w * m2.r3.y,
    r.x * m2.r0.z + r.y * m2.r1.z + r.z * m2.r2.z + r.w * m2.r3.z,
    r.x * m2.r0.w + r.y * m2.r1.w + r.z * m2.r2.w + r.w * m2.r3.w,
  );
}

function mMulti(m1, m2) {
  return {
    r0: mMultiRow(m1.r0, m2),
    r1: mMultiRow(m1.r1, m2),
    r2: mMultiRow(m1.r2, m2),
    r3: mMultiRow(m1.r3, m2),
  };
}

function vMulti(m, v) {
  return v4(
    m.r0.x * v.x + m.r0.y * v.y + m.r0.z * v.z + m.r0.w * v.w,
    m.r1.x * v.x + m.r1.y * v.y + m.r1.z * v.z + m.r1.w * v.w,
    m.r2.x * v.x + m.r2.y * v.y + m.r2.z * v.z + m.r2.w * v.w,
    m.r3.x * v.x + m.r3.y * v.y + m.r3.z * v.z + m.r3.w * v.w,
  );
}

function vMulti2(m, v) {
  return v4(
    m.r0.x * v.x + m.r0.y * v.y + m.r0.z * v.z,
    m.r1.x * v.x + m.r1.y * v.y + m.r1.z * v.z,
    m.r2.x * v.x + m.r2.y * v.y + m.r2.z * v.z,
    0.0,
  );
}

function translate(m, dx, dy, dz) {
  return mMulti({
    r0: v4(1.0, 0.0, 0.0, dx),
    r1: v4(0.0, 1.0, 0.0, dy),
    r2: v4(0.0, 0.0, 1.0, dz),
    r3: v4(0.0, 0.0, 0.0, 1.0),
  }, m);
}

function rotateX(m, phi) {
  const a = phi * PI / 180.0;
  const c = Math.cos(a);
  const s = Math.sin(a);
  return mMulti({
    r0: v4(1.0, 0.0, 0.0, 0.0),
    r1: v4(0.0, c, -s, 0.0),
    r2: v4(0.0, s, c, 0.0),
    r3: v4(0.0, 0.0, 0.0, 1.0),
  }, m);
}

function rotateY(m, phi) {
  const a = phi * PI / 180.0;
  const c = Math.cos(a);
  const s = Math.sin(a);
  return mMulti({
    r0: v4(c, 0.0, s, 0.0),
    r1: v4(0.0, 1.0, 0.0, 0.0),
    r2: v4(-s, 0.0, c, 0.0),
    r3: v4(0.0, 0.0, 0.0, 1.0),
  }, m);
}

function rotateZ(m, phi) {
  const a = phi * PI / 180.0;
  const c = Math.cos(a);
  const s = Math.sin(a);
  return mMulti({
    r0: v4(c, -s, 0.0, 0.0),
    r1: v4(s, c, 0.0, 0.0),
    r2: v4(0.0, 0.0, 1.0, 0.0),
    r3: v4(0.0, 0.0, 0.0, 1.0),
  }, m);
}

function drawLine(ds, from, to) {
  const x1 = from.x, x2 = to.x, y1 = from.y, y2 = to.y;
  const dx = Math.abs(x2 - x1), dy = Math.abs(y2 - y1);
  const sx = x2 >= x1 ? 1.0 : -1.0;
  const sy = y2 >= y1 ? 1.0 : -1.0;
  const xMajor = dx >= dy;
  const incX1 = xMajor ? 0.0 : sx;
  const incY1 = xMajor ? sy : 0.0;
  const incX2 = xMajor ? sx : 0.0;
  const incY2 = xMajor ? 0.0 : sy;
  const den = xMajor ? dx : dy;
  let num = den / 2.0;
  const numAdd = xMajor ? dy : dx;
  const numPix = Math.round(ds.lastPx + (xMajor ? dx : dy));
  let x = x1, y = y1;
  for (let i = ds.lastPx; i < numPix; i++) {
    num += numAdd;
    if (num >= den) {
      num -= den;
      x += incX1;
      y += incY1;
    }
    x += incX2;
    y += incY2;
  }
  ds.lastPx = numPix;
  ds.pxAcc += x + y;
}

function drawQube(q, normals, mQube) {
  const n0 = vMulti2(mQube, normals[0]);
  const n1 = vMulti2(mQube, normals[1]);
  const n2 = vMulti2(mQube, normals[2]);
  const n3 = vMulti2(mQube, normals[3]);
  const n4 = vMulti2(mQube, normals[4]);
  const n5 = vMulti2(mQube, normals[5]);
  const ds = { line: new Array(12).fill(false), lastPx: 0, pxAcc: 0.0 };
  const edge = (e, a, b) => {
    if (!ds.line[e]) {
      drawLine(ds, q[a], q[b]);
      ds.line[e] = true;
    }
  };
  if (n0.z < 0.0) { edge(0, 0, 1); edge(1, 1, 2); edge(2, 2, 3); edge(3, 3, 0); }
  if (n1.z < 0.0) { edge(2, 3, 2); edge(9, 2, 6); edge(6, 6, 7); edge(10, 7, 3); }
  if (n2.z < 0.0) { edge(4, 4, 5); edge(5, 5, 6); edge(6, 6, 7); edge(7, 7, 4); }
  if (n3.z < 0.0) { edge(4, 4, 5); edge(8, 5, 1); edge(0, 1, 0); edge(11, 0, 4); }
  if (n4.z < 0.0) { edge(11, 4, 0); edge(3, 0, 3); edge(10, 3, 7); edge(7, 7, 4); }
  if (n5.z < 0.0) { edge(8, 1, 5); edge(5, 5, 6); edge(9, 6, 2); edge(1, 2, 1); }
  return { px: ds.lastPx, acc: ds.pxAcc };
}

function initCube(cubeSize) {
  const s = cubeSize;
  const q = [
    v4(-s, -s, s, 1.0),
    v4(-s, s, s, 1.0),
    v4(s, s, s, 1.0),
    v4(s, -s, s, 1.0),
    v4(-s, -s, -s, 1.0),
    v4(-s, s, -s, 1.0),
    v4(s, s, -s, 1.0),
    v4(s, -s, -s, 1.0),
    v4(0.0, 0.0, 0.0, 1.0),
  ];
  const normals = [
    calcNormal(q[0], q[1], q[2]),
    calcNormal(q[3], q[2], q[6]),
    calcNormal(q[7], q[6], q[5]),
    calcNormal(q[4], q[5], q[1]),
    calcNormal(q[4], q[0], q[3]),
    calcNormal(q[1], q[5], q[6]),
  ];
  let mTrans = translate(IDENTITY, 150.0, 150.0, 20.0);
  let mQube = mMulti(mTrans, IDENTITY);
  for (let i = 8; i >= 0; i--) q[i] = vMulti(mTrans, q[i]);
  const first = drawQube(q, normals, mQube);
  let totalPx = first.px;
  let pxAcc = first.acc;
  for (let loopCount = 0; loopCount <= 50; loopCount++) {
    const c = q[8];
    mTrans = translate(IDENTITY, -c.x, -c.y, -c.z);
    mTrans = rotateX(mTrans, 1.0);
    mTrans = rotateY(mTrans, 3.0);
    mTrans = rotateZ(mTrans, 5.0);
    mTrans = translate(mTrans, c.x, c.y, c.z);
    mQube = mMulti(mTrans, mQube);
    for (let i = 8; i >= 0; i--) q[i] = vMulti(mTrans, q[i]);
    const drawn = drawQube(q, normals, mQube);
    totalPx += drawn.px;
    pxAcc += drawn.acc;
  }
  let sum = 0.0;
  for (let i = 0; i < 9; i++) sum += q[i].x + q[i].y + q[i].z + q[i].w;
  return { sum, totalPx, pxAcc };
}

let sumAcc = 0.0;
let pxTotal = 0;
let lineAcc = 0.0;
for (let iter = 0; iter < 120; iter++) {
  for (let size = 20; size <= 160; size *= 2) {
    const r = initCube(size);
    sumAcc += r.sum;
    pxTotal += r.totalPx;
    lineAcc += r.pxAcc;
  }
}
console.log(`${sumAcc.toFixed(6)} ${pxTotal} ${lineAcc.toFixed(4)}`);
