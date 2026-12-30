// n-body: the outer planets, advanced by small steps. Floating point and small records.
type Body = { x: number; y: number; z: number; vx: number; vy: number; vz: number; mass: number };
const solarMass = 4 * 3.141592653589793 * 3.141592653589793;
const year = 365.24;
const body = (x: number, y: number, z: number, vx: number, vy: number, vz: number, mass: number): Body =>
  ({ x: x, y: y, z: z, vx: vx * year, vy: vy * year, vz: vz * year, mass: mass * solarMass });

const start = (): List<Body> => {
  const planets = list(
    body(4.84143144246472090230e0, 0 - 1.16032004402742838500e0, 0 - 1.03622044471123090180e-1, 1.66007664274403694446e-3, 7.69901118419740425324e-3, 0 - 6.90460016972063023000e-5, 9.54791938424326608983e-4),
    body(8.34336671824457987170e0, 4.12479856412430479406e0, 0 - 4.03523417114321381049e-1, 0 - 2.76742510726862411505e-3, 4.99852801234917238300e-3, 2.30417297573763929095e-5, 2.85885980666130812415e-4),
    body(1.28943695621391309931e1, 0 - 1.51111514016986304500e1, 0 - 2.23307578892655732680e-1, 2.96460137564761618235e-3, 2.37847173959480950905e-3, 0 - 2.96589568540237561777e-5, 4.36624404335156298864e-5),
    body(1.53796971148509165061e1, 0 - 2.59193146099879640000e1, 1.79258772950371181309e-1, 2.68067772490322322440e-3, 1.62824170038242295273e-3, 0 - 9.51592254519715870000e-5, 5.15138902046611451319e-5),
  );
  const momentum = planets.fold({ x: 0.0, y: 0.0, z: 0.0 }, (p, b) => ({ x: p.x + b.vx * b.mass, y: p.y + b.vy * b.mass, z: p.z + b.vz * b.mass }));
  const sun: Body = { x: 0, y: 0, z: 0, vx: 0 - momentum.x / solarMass, vy: 0 - momentum.y / solarMass, vz: 0 - momentum.z / solarMass, mass: solarMass };
  return list(sun).concat(planets);
};

// one pair pulls on each other; both velocities change
const pair = (bodies: List<Body>, i: Int, j: Int, dt: number): List<Body> => {
  const a = bodies.at(i);
  const b = bodies.at(j);
  const dx = a.x - b.x;
  const dy = a.y - b.y;
  const dz = a.z - b.z;
  const d2 = dx * dx + dy * dy + dz * dz;
  const mag = dt / (d2 * d2.sqrt());
  return bodies
    .set(i, { x: a.x, y: a.y, z: a.z, vx: a.vx - dx * b.mass * mag, vy: a.vy - dy * b.mass * mag, vz: a.vz - dz * b.mass * mag, mass: a.mass })
    .set(j, { x: b.x, y: b.y, z: b.z, vx: b.vx + dx * a.mass * mag, vy: b.vy + dy * a.mass * mag, vz: b.vz + dz * a.mass * mag, mass: b.mass });
};
const pairs = (bodies: List<Body>, i: Int, j: Int, dt: number): List<Body> =>
  bodies.len() <= i ? bodies
  : bodies.len() <= j ? pairs(bodies, i + 1, i + 2, dt)
  : pairs(pair(bodies, i, j, dt), i, j + 1, dt);
const move = (bodies: List<Body>, i: Int, dt: number): List<Body> => {
  return bodies.len() <= i ? bodies : move(bodies.update(i, (b) =>
    ({ x: b.x + dt * b.vx, y: b.y + dt * b.vy, z: b.z + dt * b.vz, vx: b.vx, vy: b.vy, vz: b.vz, mass: b.mass })), i + 1, dt);
};
const run = (bodies: List<Body>, steps: Int): List<Body> =>
  steps <= 0 ? bodies : run(move(pairs(bodies, 0, 1, 0.01), 0, 0.01), steps - 1);

const energy = (bodies: List<Body>): number =>
  bodies.enumerate().fold(0.0, (total, e) => {
    const b = e.item;
    const kinetic = 0.5 * b.mass * (b.vx * b.vx + b.vy * b.vy + b.vz * b.vz);
    return bodies.drop(e.index + 1).fold(total + kinetic, (t, o) => {
      const dx = b.x - o.x;
      const dy = b.y - o.y;
      const dz = b.z - o.z;
      return t - b.mass * o.mass / (dx * dx + dy * dy + dz * dz).sqrt();
    });
  });

export const main: Main = print(energy(start()).toFixed(9), energy(run((start()), 1000000)).toFixed(9));
