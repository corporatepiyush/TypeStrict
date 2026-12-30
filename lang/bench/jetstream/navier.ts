// Navier-Stokes fluid solver (Jos Stam's), as in Octane's navier-stokes: dense loops over
// flat arrays of floats.
const n = 128;
const row = n + 2;
const size = 16900;
const ix = (i: Int, j: Int): Int => i + row * j;

// sides of the box: mirror or negate the neighbouring cell
const side = (x: List<number>, to: Int, from: Int, flip: number): List<number> => {
  const value = flip * x.at(from);
  return x.set(to, value);
};
const edges = (x: List<number>, b: Int, i: Int): List<number> => {
  const flipX = b === 1 ? -1.0 : 1.0;
  const flipY = b === 2 ? -1.0 : 1.0;
  const left = side(x, ix(0, i), ix(1, i), flipX);
  const right = side(left, ix(n + 1, i), ix(n, i), flipX);
  const bottom = side(right, ix(i, 0), ix(i, 1), flipY);
  const top = side(bottom, ix(i, n + 1), ix(i, n), flipY);
  return n <= i ? top : edges(top, b, i + 1);
};
const corner = (x: List<number>, at: Int, one: Int, other: Int): List<number> => {
  const value = 0.5 * (x.at(one) + x.at(other));
  return x.set(at, value);
};
const boundary = (x: List<number>, b: Int): List<number> => {
  const e = edges(x, b, 1);
  const m = n + 1;
  const c1 = corner(e, ix(0, 0), ix(1, 0), ix(0, 1));
  const c2 = corner(c1, ix(0, m), ix(1, m), ix(0, n));
  const c3 = corner(c2, ix(m, 0), ix(n, 0), ix(m, 1));
  return corner(c3, ix(m, m), ix(n, m), ix(m, n));
};
const solveRow = (x: List<number>, x0: List<number>, a: number, invC: number, j: Int, i: Int, last: number): List<number> => {
  const at = ix(i, j);
  const value = (x0.at(at) + a * (last + x.at(at + 1) + x.at(at - row) + x.at(at + row))) * invC;
  return n < i ? x : solveRow(x.set(at, value), x0, a, invC, j, i + 1, value);
};
const sweep = (x: List<number>, x0: List<number>, a: number, invC: number, j: Int): List<number> =>
  n < j ? x : sweep(solveRow(x, x0, a, invC, j, 1, x.at(ix(0, j))), x0, a, invC, j + 1);
const solve = (x: List<number>, x0: List<number>, a: number, c: number, b: Int, k: Int): List<number> =>
  k <= 0 ? x : solve(boundary(sweep(x, x0, a, 1 / c, 1), b), x0, a, c, b, k - 1);

const iterations = 20;
const diffuse = (x: List<number>, x0: List<number>, b: Int): List<number> => solve(x, x0, 0, 1, b, iterations);

type Pair = { first: List<number>; second: List<number> };
const h = -0.5 / 128;
const divergence = (p: Pair, u: List<number>, v: List<number>, i: Int, j: Int): Pair => {
  const at = ix(i, j);
  return n < j ? p
    : n < i ? divergence(p, u, v, 1, j + 1)
    : divergence({ first: p.first.set(at, 0), second: p.second.set(at, h * (u.at(at + 1) - u.at(at - 1) + v.at(at + row) - v.at(at - row))) }, u, v, i + 1, j);
};
const gradient = (u: List<number>, v: List<number>, p: List<number>, i: Int, j: Int): Pair => {
  const at = ix(i, j);
  const scale = 0.5 * 128;
  return n < j ? { first: u, second: v }
    : n < i ? gradient(u, v, p, 1, j + 1)
    : gradient(u.set(at, u.at(at) - scale * (p.at(at + 1) - p.at(at - 1))),
               v.set(at, v.at(at) - scale * (p.at(at + row) - p.at(at - row))), p, i + 1, j);
};
type Field = { u: List<number>; v: List<number>; p: List<number>; div: List<number> };
const project = (f: Field): Field => {
  const d = divergence({ first: f.p, second: f.div }, f.u, f.v, 1, 1);
  const div = boundary(d.second, 0);
  const p = solve(boundary(d.first, 0), div, 1, 4, 0, iterations);
  const g = gradient(f.u, f.v, p, 1, 1);
  return { u: boundary(g.first, 1), v: boundary(g.second, 2), p: p, div: div };
};

const floor = (x: number): Int => x.toInt().orElse(0);
const clamp = (x: number): number => x.max(0.5).min(128.5);
const advect = (d: List<number>, d0: List<number>, u: List<number>, v: List<number>, b: Int, i: Int, j: Int, dt: number): List<number> => {
  const at = ix(i, j);
  const x = clamp(i.toFloat() - dt * 128 * u.at(at));
  const y = clamp(j.toFloat() - dt * 128 * v.at(at));
  const i0 = floor(x);
  const j0 = floor(y);
  const s1 = x - i0.toFloat();
  const t1 = y - j0.toFloat();
  return n < j ? boundary(d, b)
    : n < i ? advect(d, d0, u, v, b, 1, j + 1, dt)
    : advect(d.set(at, (1 - s1) * ((1 - t1) * d0.at(ix(i0, j0)) + t1 * d0.at(ix(i0, j0 + 1))) + s1 * ((1 - t1) * d0.at(ix(i0 + 1, j0)) + t1 * d0.at(ix(i0 + 1, j0 + 1)))), d0, u, v, b, i + 1, j, dt);
};

type State = { dens: List<number>; dens0: List<number>; u: List<number>; u0: List<number>; v: List<number>; v0: List<number> };
const add = (x: List<number>, at: Int, value: number): List<number> => x.set(at, x.at(at) + value);
const sources = (s: State, k: Int): State => {
  const i = k * 17 % 127 + 1;
  const j = k * 31 % 127 + 1;
  return k <= 0 ? s : sources({ dens: add(s.dens, ix(i, j), 5), dens0: s.dens0, u: add(s.u, ix(i, j), 0.3), u0: s.u0, v: add(s.v, ix(j, i), 0.2), v0: s.v0 }, k - 1);
};
const frame = (s: State): State => {
  const dt = 0.1;
  const u1 = diffuse(s.u0, s.u, 1);
  const v1 = diffuse(s.v0, s.v, 2);
  const a = project({ u: u1, v: v1, p: s.u, div: s.v });
  const u2 = advect(a.p, a.u, a.u, a.v, 1, 1, 1, dt);
  const v2 = advect(a.div, a.v, a.u, a.v, 2, 1, 1, dt);
  const b = project({ u: u2, v: v2, p: a.u, div: a.v });
  const d1 = diffuse(s.dens0, s.dens, 0);
  const d2 = advect(s.dens, d1, b.u, b.v, 0, 1, 1, dt);
  return { dens: d2, dens0: d1, u: b.u, u0: b.p, v: b.v, v0: b.div };
};
const frames = (s: State, k: Int): State => k <= 0 ? s : frames(frame(sources(s, 20)), k - 1);
const blank = (_: Int): List<number> => filled(16900, 0.0);

const run = (): string => {
  const s = frames({ dens: blank(size), dens0: blank(size), u: blank(size), u0: blank(size), v: blank(size), v0: blank(size) }, 15);
  return `${s.dens.sum().toFixed(6)} ${s.u.fold(0.0, (t, x) => t + x.abs()).toFixed(6)}`;
};
export const main: Main = run();
