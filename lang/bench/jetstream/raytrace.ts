// A small ray tracer (as in JetStream's raytrace): vectors as small records, spheres, one
// light, shadows and mirror reflections.
type Vec3 = { x: number; y: number; z: number };
type Sphere = { centre: Vec3; radius: number; shade: number; mirror: number };
type Hit = { distance: number; which: Int };

const v = (x: number, y: number, z: number): Vec3 => ({ x: x, y: y, z: z });
const add = (a: Vec3, b: Vec3): Vec3 => v(a.x + b.x, a.y + b.y, a.z + b.z);
const sub = (a: Vec3, b: Vec3): Vec3 => v(a.x - b.x, a.y - b.y, a.z - b.z);
const scale = (a: Vec3, k: number): Vec3 => v(a.x * k, a.y * k, a.z * k);
const dot = (a: Vec3, b: Vec3): number => a.x * b.x + a.y * b.y + a.z * b.z;
const unit_ = (a: Vec3): Vec3 => scale(a, 1 / dot(a, a).sqrt());

const scene = list<Sphere>(
  { centre: v(0, -1004, 20), radius: 1000, shade: 0.6, mirror: 0.2 },
  { centre: v(-3, 0, 18), radius: 2, shade: 0.9, mirror: 0.3 },
  { centre: v(2, 1, 22), radius: 3, shade: 0.4, mirror: 0.6 },
  { centre: v(0, -2, 14), radius: 1, shade: 0.8, mirror: 0 },
  { centre: v(5, -2, 16), radius: 1.5, shade: 0.7, mirror: 0.4 },
);
const light = unit_(v(-1, 1, -1));
const far = 1000000000.0;

const distanceTo = (s: Sphere, origin: Vec3, direction: Vec3): number => {
  const offset = sub(origin, s.centre);
  const b = dot(offset, direction);
  const c = dot(offset, offset) - s.radius * s.radius;
  const under = b * b - c;
  return under < 0 ? far : (0 - b - under.sqrt() > 0.001 ? 0 - b - under.sqrt() : far);
};
const nearest = (origin: Vec3, direction: Vec3, i: Int, best: Hit): Hit =>
  match(scene.get(i), {
    none: () => best,
    some: (s) => {
      const d = distanceTo(s.value, origin, direction);
      return nearest(origin, direction, i + 1, d < best.distance ? { distance: d, which: i } : best);
    },
  });
const nothing: Hit = { distance: far, which: -1 };

const trace = (origin: Vec3, direction: Vec3, depth: Int): number => {
  const hit = nearest(origin, direction, 0, nothing);
  return match(scene.get(hit.which), {
    none: () => 0.1,
    some: (s) => {
      const point = add(origin, scale(direction, hit.distance));
      const normal = unit_(sub(point, s.value.centre));
      const facing = dot(normal, light).max(0);
      const shadowed = nearest(point, light, 0, nothing).which <= -1;
      const local = s.value.shade * (0.2 + (shadowed ? 0.8 * facing : 0));
      const bounce = sub(direction, scale(normal, 2 * dot(direction, normal)));
      return depth <= 0 || s.value.mirror === 0.0 ? local
        : local * (1 - s.value.mirror) + s.value.mirror * trace(point, bounce, depth - 1);
    },
  });
};

const width = 480;
const height = 360;
const row = (y: Int, x: Int, total: number): number => {
  const direction = unit_(v((x.toFloat() - 240) / 360, (180 - y.toFloat()) / 360, 1));
  return width <= x ? total : row(y, x + 1, total + trace(v(0, 0, 0), direction, 3));
};
const image = (y: Int, total: number): number => height <= y ? total : image(y + 1, row(y, 0, total));
export const main: Main = image(0, 0).toFixed(6);
