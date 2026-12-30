// 3D Triangle-Mesh Raytracer (JetStream 3 / SunSpider 3d-raytrace):
// Barycentric triangle intersection, reflective checkerboard floor shader,
// multi-light shadow rays, reflections, and perspective camera matrix.

type Vec3 = { x: number; y: number; z: number };
type Material = { color: Vec3; reflection: number };
type Light = { pos: Vec3; colour: Vec3 };
type Triangle = {
  axis: Int;
  u: Int;
  v: Int;
  normal: Vec3;
  nu: number;
  nv: number;
  nd: number;
  eu: number;
  ev: number;
  nu1: number;
  nv1: number;
  nu2: number;
  nv2: number;
  material: Material;
  isFloor: boolean;
};
type Scene = {
  triangles: List<Triangle>;
  lights: List<Light>;
  ambient: Vec3;
  background: Vec3;
};
type Camera = {
  origin: Vec3;
  d0: Vec3;
  d1: Vec3;
  d2: Vec3;
  d3: Vec3;
};
type Hit = { dist: number; index: Int };
type RenderAcc = { r: number; g: number; b: number; rgbInt: Int };

const v3 = (x: number, y: number, z: number): Vec3 => ({ x: x, y: y, z: z });
const add = (a: Vec3, b: Vec3): Vec3 => v3(a.x + b.x, a.y + b.y, a.z + b.z);
const sub = (a: Vec3, b: Vec3): Vec3 => v3(a.x - b.x, a.y - b.y, a.z - b.z);
const scalev = (a: Vec3, b: Vec3): Vec3 => v3(a.x * b.x, a.y * b.y, a.z * b.z);
const scale = (a: Vec3, k: number): Vec3 => v3(a.x * k, a.y * k, a.z * k);
const dot = (a: Vec3, b: Vec3): number => a.x * b.x + a.y * b.y + a.z * b.z;
const cross = (a: Vec3, b: Vec3): Vec3 =>
  v3(a.y * b.z - a.z * b.y, a.z * b.x - a.x * b.z, a.x * b.y - a.y * b.x);
const lengthVec = (a: Vec3): number => (a.x * a.x + a.y * a.y + a.z * a.z).sqrt();
const normalise = (a: Vec3): Vec3 => {
  const len = lengthVec(a);
  return v3(a.x / len, a.y / len, a.z / len);
};
const comp = (a: Vec3, axis: Int): number => axis === 0 ? a.x : axis === 1 ? a.y : a.z;

const makeTriangle = (p1: Vec3, p2: Vec3, p3: Vec3, isFloor: boolean): Triangle => {
  const edge1 = sub(p3, p1);
  const edge2 = sub(p2, p1);
  const normal = cross(edge1, edge2);
  const ax = normal.x.abs();
  const ay = normal.y.abs();
  const az = normal.z.abs();
  const axis: Int = ax > ay ? (ax > az ? 0 : 2) : (ay > az ? 1 : 2);
  const u: Int = (axis + 1) % 3;
  const v: Int = (axis + 2) % 3;
  const u1 = comp(edge1, u);
  const v1 = comp(edge1, v);
  const u2 = comp(edge2, u);
  const v2 = comp(edge2, v);
  const nAxis = comp(normal, axis);
  const det = u1 * v2 - v1 * u2;
  return {
    axis: axis,
    u: u,
    v: v,
    normal: normalise(normal),
    nu: comp(normal, u) / nAxis,
    nv: comp(normal, v) / nAxis,
    nd: dot(normal, p1) / nAxis,
    eu: comp(p1, u),
    ev: comp(p1, v),
    nu1: u1 / det,
    nv1: (0.0 - v1) / det,
    nu2: v2 / det,
    nv2: (0.0 - u2) / det,
    material: { color: v3(0.7, 0.7, 0.7), reflection: 0.0 },
    isFloor: isFloor,
  };
};

const triIntersect = (tri: Triangle, orig: Vec3, dir: Vec3, near: number, far: number): Option<number> => {
  const d = comp(dir, tri.axis) + tri.nu * comp(dir, tri.u) + tri.nv * comp(dir, tri.v);
  const t = d === 0.0
    ? -1.0
    : (tri.nd - comp(orig, tri.axis) - tri.nu * comp(orig, tri.u) - tri.nv * comp(orig, tri.v)) / d;
  const inRange = d !== 0.0 && t >= near && t <= far;
  const pu = comp(orig, tri.u) + t * comp(dir, tri.u) - tri.eu;
  const pv = comp(orig, tri.v) + t * comp(dir, tri.v) - tri.ev;
  const a2 = pv * tri.nu1 + pu * tri.nv1;
  const a3 = pu * tri.nu2 + pv * tri.nv2;
  return inRange && a2 >= -1e-9 && a3 >= -1e-9 && a2 + a3 <= 1.0 + 1e-9 ? some(t) : none();
};

const rem2 = (a: number): number => a - (a / 2.0).trunc() * 2.0;
const posMod2 = (a: number): number => rem2(rem2(a) + 2.0);

const floorGreen: Material = { color: v3(0.0, 0.4, 0.0), reflection: 0.0 };
const floorGrey: Material = { color: v3(0.4, 0.4, 0.4), reflection: 1.0 };

const floorShader = (pos: Vec3): Material => {
  const x = posMod2(pos.x / 32.0);
  const z = posMod2(pos.z / 32.0 + 0.3);
  return (x < 1.0) !== (z < 1.0) ? floorGrey : floorGreen;
};

const findClosest = (
  tris: List<Triangle>,
  orig: Vec3,
  dir: Vec3,
  near: number,
  far: number,
  i: Int,
  best: Hit,
): Hit =>
  i >= tris.len()
    ? best
    : match(triIntersect(tris.at(i), orig, dir, near, far), {
        none: () => findClosest(tris, orig, dir, near, far, i + 1, best),
        some: (hit) =>
          hit.value > far || hit.value < near
            ? findClosest(tris, orig, dir, near, far, i + 1, best)
            : findClosest(tris, orig, dir, near, hit.value, i + 1, { dist: hit.value, index: i }),
      });

const isBlocked = (tris: List<Triangle>, orig: Vec3, dir: Vec3, far: number, i: Int): boolean =>
  i >= tris.len()
    ? false
    : match(triIntersect(tris.at(i), orig, dir, 0.0001, far), {
        none: () => isBlocked(tris, orig, dir, far, i + 1),
        some: (hit) =>
          hit.value > far || hit.value < 0.0001
            ? isBlocked(tris, orig, dir, far, i + 1)
            : true,
      });

const shadeLights = (
  scene: Scene,
  hit: Vec3,
  normal: Vec3,
  i: Int,
  acc: Vec3,
): Vec3 =>
  match(scene.lights.get(i), {
    none: () => acc,
    some: (found) => {
      const light = found.value;
      const toLight = sub(light.pos, hit);
      const dist = lengthVec(toLight);
      const dir = scale(toLight, 1.0 / dist);
      const shadowDist = dist - 0.0001;
      const nl = dot(normal, dir);
      const next = !isBlocked(scene.triangles, hit, dir, shadowDist, 0) && nl > 0.0
        ? add(acc, scale(light.colour, nl))
        : acc;
      return shadeLights(scene, hit, normal, i + 1, next);
    },
  });

const sceneIntersect = (
  scene: Scene,
  orig: Vec3,
  dir: Vec3,
  near: number,
  far: number,
  depth: Int,
): Vec3 => {
  const best = findClosest(scene.triangles, orig, dir, near, far, 0, { dist: far, index: -1 });
  return best.index < 0
    ? scene.background
    : (() => {
        const tri = scene.triangles.at(best.index);
        const hit = add(orig, scale(dir, best.dist));
        const normal = dot(dir, tri.normal) > 0.0
          ? v3(0.0 - tri.normal.x, 0.0 - tri.normal.y, 0.0 - tri.normal.z)
          : tri.normal;
        const mat = tri.isFloor ? floorShader(hit) : tri.material;
        const doReflect = mat.reflection > 0.001 && depth > 0;
        const reflDir = add(scale(normal, -2.0 * dot(dir, normal)), dir);
        return doReflect && mat.reflection >= 0.999999
          ? sceneIntersect(scene, hit, reflDir, 0.0001, 1000000.0, depth - 1)
          : (() => {
              const lit = scalev(shadeLights(scene, hit, normal, 0, scene.ambient), mat.color);
              return doReflect
                ? add(
                    scale(lit, 1.0 - mat.reflection),
                    scale(sceneIntersect(scene, hit, reflDir, 0.0001, 1000000.0, depth - 1), mat.reflection),
                  )
                : lit;
            })();
      })();
};

const transformMat = (m: List<number>, v: Vec3): Vec3 => v3(
  m.at(0) * v.x + m.at(1) * v.y + m.at(2) * v.z + m.at(3),
  m.at(4) * v.x + m.at(5) * v.y + m.at(6) * v.z + m.at(7),
  m.at(8) * v.x + m.at(9) * v.y + m.at(10) * v.z + m.at(11),
);

const makeCamera = (origin: Vec3, lookat: Vec3, up: Vec3): Camera => {
  const zaxis = normalise(sub(lookat, origin));
  const xaxis = normalise(cross(up, zaxis));
  const yaxis = normalise(cross(xaxis, v3(0.0 - zaxis.x, 0.0 - zaxis.y, 0.0 - zaxis.z)));
  // Inverted orthonormal basis matrix with zero translation (matches Camera + invertMatrix).
  const m = list(
    xaxis.x, yaxis.x, zaxis.x, 0.0,
    xaxis.y, yaxis.y, zaxis.y, 0.0,
    xaxis.z, yaxis.z, zaxis.z, 0.0,
    0.0, 0.0, 0.0, 0.0,
  );
  return {
    origin: origin,
    d0: transformMat(m, normalise(v3(-0.7, 0.7, 1.0))),
    d1: transformMat(m, normalise(v3(0.7, 0.7, 1.0))),
    d2: transformMat(m, normalise(v3(0.7, -0.7, 1.0))),
    d3: transformMat(m, normalise(v3(-0.7, -0.7, 1.0))),
  };
};

const buildScene = (): Scene => {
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
  const triangles = list(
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
  );
  const lights = list<Light>(
    { pos: v3(20.0, 38.0, -22.0), colour: v3(0.7, 0.3, 0.3) },
    { pos: v3(-23.0, 40.0, 17.0), colour: v3(0.7, 0.3, 0.3) },
    { pos: v3(23.0, 20.0, 17.0), colour: v3(0.7, 0.7, 0.7) },
  );
  return {
    triangles: triangles,
    lights: lights,
    ambient: v3(0.1, 0.1, 0.1),
    background: v3(0.8, 0.8, 1.0),
  };
};

const renderRow = (
  cam: Camera,
  scene: Scene,
  dir0: Vec3,
  dir1: Vec3,
  width: Int,
  x: Int,
  acc: RenderAcc,
): RenderAcc => {
  const xp = x.toFloat() / width.toFloat();
  const origin = add(scale(cam.origin, xp), scale(cam.origin, 1.0 - xp));
  const dir = normalise(add(scale(dir0, xp), scale(dir1, 1.0 - xp)));
  const c = sceneIntersect(scene, origin, dir, 0.0, 1000000000.0, 4);
  const ri = (c.x * 255.0).floor().toInt().orElse(0)
    + (c.y * 255.0).floor().toInt().orElse(0)
    + (c.z * 255.0).floor().toInt().orElse(0);
  return x >= width
    ? acc
    : renderRow(cam, scene, dir0, dir1, width, x + 1, {
        r: acc.r + c.x,
        g: acc.g + c.y,
        b: acc.b + c.z,
        rgbInt: acc.rgbInt + ri,
      });
};

const renderAll = (
  cam: Camera,
  scene: Scene,
  width: Int,
  height: Int,
  y: Int,
  acc: RenderAcc,
): RenderAcc => {
  const yf = y.toFloat() / height.toFloat();
  const dir0 = add(scale(cam.d0, yf), scale(cam.d3, 1.0 - yf));
  const dir1 = add(scale(cam.d1, yf), scale(cam.d2, 1.0 - yf));
  return y >= height
    ? acc
    : renderAll(cam, scene, width, height, y + 1, renderRow(cam, scene, dir0, dir1, width, 0, acc));
};

const runSceneOnce = (size: Int, acc: RenderAcc): RenderAcc => {
  const scene = buildScene();
  const cam = makeCamera(v3(-40.0, 40.0, 40.0), v3(0.0, 0.0, 0.0), v3(0.0, 1.0, 0.0));
  return renderAll(cam, scene, size, size, 0, acc);
};

const runIters = (n: Int, size: Int, acc: RenderAcc): RenderAcc =>
  n <= 0 ? acc : runIters(n - 1, size, runSceneOnce(size, acc));

const run = (): string => {
  const res = runIters(100, 30, { r: 0.0, g: 0.0, b: 0.0, rgbInt: 0 });
  return `${res.r.toFixed(6)} ${res.g.toFixed(6)} ${res.b.toFixed(6)} ${res.rgbInt.show()}`;
};

export const main: Main = run();
