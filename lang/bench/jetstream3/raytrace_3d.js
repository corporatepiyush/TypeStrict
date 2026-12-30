// 3D Triangle-Mesh Raytracer (JetStream 3 / SunSpider 3d-raytrace) — Node.js twin.
"use strict";

const v3 = (x, y, z) => ({ x, y, z });
const add = (a, b) => v3(a.x + b.x, a.y + b.y, a.z + b.z);
const sub = (a, b) => v3(a.x - b.x, a.y - b.y, a.z - b.z);
const scalev = (a, b) => v3(a.x * b.x, a.y * b.y, a.z * b.z);
const scale = (a, k) => v3(a.x * k, a.y * k, a.z * k);
const dot = (a, b) => a.x * b.x + a.y * b.y + a.z * b.z;
const cross = (a, b) => v3(a.y * b.z - a.z * b.y, a.z * b.x - a.x * b.z, a.x * b.y - a.y * b.x);
const lengthVec = (a) => Math.sqrt(a.x * a.x + a.y * a.y + a.z * a.z);
const normalise = (a) => {
  const len = lengthVec(a);
  return v3(a.x / len, a.y / len, a.z / len);
};
const comp = (a, axis) => (axis === 0 ? a.x : axis === 1 ? a.y : a.z);

function makeTriangle(p1, p2, p3, isFloor) {
  const edge1 = sub(p3, p1);
  const edge2 = sub(p2, p1);
  const normal = cross(edge1, edge2);
  const ax = Math.abs(normal.x), ay = Math.abs(normal.y), az = Math.abs(normal.z);
  const axis = ax > ay ? (ax > az ? 0 : 2) : (ay > az ? 1 : 2);
  const u = (axis + 1) % 3;
  const v = (axis + 2) % 3;
  const u1 = comp(edge1, u), v1 = comp(edge1, v);
  const u2 = comp(edge2, u), v2 = comp(edge2, v);
  const nAxis = comp(normal, axis);
  const det = u1 * v2 - v1 * u2;
  return {
    axis, u, v,
    normal: normalise(normal),
    nu: comp(normal, u) / nAxis,
    nv: comp(normal, v) / nAxis,
    nd: dot(normal, p1) / nAxis,
    eu: comp(p1, u),
    ev: comp(p1, v),
    nu1: u1 / det,
    nv1: -v1 / det,
    nu2: v2 / det,
    nv2: -u2 / det,
    material: { color: v3(0.7, 0.7, 0.7), reflection: 0.0 },
    isFloor,
  };
}

function triIntersect(tri, orig, dir, near, far) {
  const d = comp(dir, tri.axis) + tri.nu * comp(dir, tri.u) + tri.nv * comp(dir, tri.v);
  if (d === 0.0) return null;
  const t = (tri.nd - comp(orig, tri.axis) - tri.nu * comp(orig, tri.u) - tri.nv * comp(orig, tri.v)) / d;
  if (!(t >= near && t <= far)) return null;
  const pu = comp(orig, tri.u) + t * comp(dir, tri.u) - tri.eu;
  const pv = comp(orig, tri.v) + t * comp(dir, tri.v) - tri.ev;
  const a2 = pv * tri.nu1 + pu * tri.nv1;
  if (a2 < -1e-9) return null;
  const a3 = pu * tri.nu2 + pv * tri.nv2;
  if (a3 < -1e-9 || a2 + a3 > 1.0 + 1e-9) return null;
  return t;
}

const rem2 = (a) => a - Math.trunc(a / 2.0) * 2.0;
const posMod2 = (a) => rem2(rem2(a) + 2.0);
const floorGreen = { color: v3(0.0, 0.4, 0.0), reflection: 0.0 };
const floorGrey = { color: v3(0.4, 0.4, 0.4), reflection: 1.0 };

function floorShader(pos) {
  const x = posMod2(pos.x / 32.0);
  const z = posMod2(pos.z / 32.0 + 0.3);
  return (x < 1.0) !== (z < 1.0) ? floorGrey : floorGreen;
}

function isBlocked(tris, orig, dir, far) {
  for (let i = 0; i < tris.length; i++) {
    const d = triIntersect(tris[i], orig, dir, 0.0001, far);
    if (d !== null && d <= far && d >= 0.0001) return true;
  }
  return false;
}

function sceneIntersect(scene, orig, dir, near, far, depth) {
  let closest = -1;
  let bestT = far;
  const tris = scene.triangles;
  for (let i = 0; i < tris.length; i++) {
    const d = triIntersect(tris[i], orig, dir, near, bestT);
    if (d !== null && d <= bestT && d >= near) {
      bestT = d;
      closest = i;
    }
  }
  if (closest < 0) return scene.background;
  const tri = tris[closest];
  const hit = add(orig, scale(dir, bestT));
  const normal = dot(dir, tri.normal) > 0.0
    ? v3(-tri.normal.x, -tri.normal.y, -tri.normal.z)
    : tri.normal;
  const mat = tri.isFloor ? floorShader(hit) : tri.material;
  const doReflect = mat.reflection > 0.001 && depth > 0;
  let reflected = null;
  if (doReflect) {
    const reflDir = add(scale(normal, -2.0 * dot(dir, normal)), dir);
    reflected = sceneIntersect(scene, hit, reflDir, 0.0001, 1000000.0, depth - 1);
    if (mat.reflection >= 0.999999) return reflected;
  }
  let l = scene.ambient;
  for (let i = 0; i < scene.lights.length; i++) {
    const light = scene.lights[i];
    const toLight = sub(light.pos, hit);
    const dist = lengthVec(toLight);
    const ldir = scale(toLight, 1.0 / dist);
    if (!isBlocked(tris, hit, ldir, dist - 0.0001)) {
      const nl = dot(normal, ldir);
      if (nl > 0.0) l = add(l, scale(light.colour, nl));
    }
  }
  const lit = scalev(l, mat.color);
  if (reflected !== null) {
    return add(scale(lit, 1.0 - mat.reflection), scale(reflected, mat.reflection));
  }
  return lit;
}

function transformMat(m, v) {
  return v3(
    m[0] * v.x + m[1] * v.y + m[2] * v.z + m[3],
    m[4] * v.x + m[5] * v.y + m[6] * v.z + m[7],
    m[8] * v.x + m[9] * v.y + m[10] * v.z + m[11],
  );
}

function makeCamera(origin, lookat, up) {
  const zaxis = normalise(sub(lookat, origin));
  const xaxis = normalise(cross(up, zaxis));
  const yaxis = normalise(cross(xaxis, v3(-zaxis.x, -zaxis.y, -zaxis.z)));
  const m = [
    xaxis.x, yaxis.x, zaxis.x, 0.0,
    xaxis.y, yaxis.y, zaxis.y, 0.0,
    xaxis.z, yaxis.z, zaxis.z, 0.0,
    0.0, 0.0, 0.0, 0.0,
  ];
  return {
    origin,
    d0: transformMat(m, normalise(v3(-0.7, 0.7, 1.0))),
    d1: transformMat(m, normalise(v3(0.7, 0.7, 1.0))),
    d2: transformMat(m, normalise(v3(0.7, -0.7, 1.0))),
    d3: transformMat(m, normalise(v3(-0.7, -0.7, 1.0))),
  };
}

function buildScene() {
  const tfl = v3(-10.0, 10.0, -10.0);
  const tfr = v3(10.0, 10.0, -10.0);
  const tbl = v3(-10.0, 10.0, 10.0);
  const tbr = v3(10.0, 10.0, 10.0);
  const bfl = v3(-10.0, -10.0, -10.0);
  const bfr = v3(10.0, -10.0, -10.0);
  const bbl = v3(-10.0, -10.0, 10.0);
  const bbr = v3(10.0, -10.0, 10.0);
  const ffl = v3(-1000.0, -30.0, -1000.0);
  const ffr = v3(1000.0, -30.0, -1000.0);
  const fbl = v3(-1000.0, -30.0, 1000.0);
  const fbr = v3(1000.0, -30.0, 1000.0);
  return {
    triangles: [
      makeTriangle(tfl, tfr, bfr, false),
      makeTriangle(tfl, bfr, bfl, false),
      makeTriangle(tbl, tbr, bbr, false),
      makeTriangle(tbl, bbr, bbl, false),
      makeTriangle(tbl, tfl, bbl, false),
      makeTriangle(tfl, bfl, bbl, false),
      makeTriangle(tbr, tfr, bbr, false),
      makeTriangle(tfr, bfr, bbr, false),
      makeTriangle(tbl, tbr, tfr, false),
      makeTriangle(tbl, tfr, tfl, false),
      makeTriangle(bbl, bbr, bfr, false),
      makeTriangle(bbl, bfr, bfl, false),
      makeTriangle(fbl, fbr, ffr, true),
      makeTriangle(fbl, ffr, ffl, true),
    ],
    lights: [
      { pos: v3(20.0, 38.0, -22.0), colour: v3(0.7, 0.3, 0.3) },
      { pos: v3(-23.0, 40.0, 17.0), colour: v3(0.7, 0.3, 0.3) },
      { pos: v3(23.0, 20.0, 17.0), colour: v3(0.7, 0.7, 0.7) },
    ],
    ambient: v3(0.1, 0.1, 0.1),
    background: v3(0.8, 0.8, 1.0),
  };
}

const size = 30;
let rSum = 0.0, gSum = 0.0, bSum = 0.0, rgbInt = 0;
for (let iter = 0; iter < 100; iter++) {
  const scene = buildScene();
  const cam = makeCamera(v3(-40.0, 40.0, 40.0), v3(0.0, 0.0, 0.0), v3(0.0, 1.0, 0.0));
  for (let y = 0; y < size; y++) {
    const yf = y / size;
    const dir0 = add(scale(cam.d0, yf), scale(cam.d3, 1.0 - yf));
    const dir1 = add(scale(cam.d1, yf), scale(cam.d2, 1.0 - yf));
    for (let x = 0; x < size; x++) {
      const xp = x / size;
      const origin = add(scale(cam.origin, xp), scale(cam.origin, 1.0 - xp));
      const dir = normalise(add(scale(dir0, xp), scale(dir1, 1.0 - xp)));
      const c = sceneIntersect(scene, origin, dir, 0.0, 1000000000.0, 4);
      rSum += c.x;
      gSum += c.y;
      bSum += c.z;
      rgbInt += Math.floor(c.x * 255.0) + Math.floor(c.y * 255.0) + Math.floor(c.z * 255.0);
    }
  }
}
console.log(`${rSum.toFixed(6)} ${gSum.toFixed(6)} ${bSum.toFixed(6)} ${rgbInt}`);
