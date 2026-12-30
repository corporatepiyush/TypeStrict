// 4th-Order Runge-Kutta (RK4) Coupled ODE Physics Integrator
// Uses Idris std/units dimensional algebra (Quantity<{ m: 1 }>, Quantity<{ s: 1 }>,
// Quantity<{ m: 1; s: -1 }>, Quantity<{ m: 1; s: -2 }>, Quantity<{ kg: 1 }>,
// Quantity<{ kg: 1; m: 2; s: -2 }>, quantity, ratio) and Finite float verification.
// Integrates:
// (a) 2-body Kepler planetary orbit (20,000 RK4 steps)
// (b) Coupled damped harmonic oscillators (20,000 RK4 steps)
// (c) Lotka-Volterra predator-prey system (10,000 RK4 steps)

import { Quantity, quantity, ratio } from "std/units";

type Metres = Quantity<{ m: 1 }>;
type Seconds = Quantity<{ s: 1 }>;
type Speed = Quantity<{ m: 1; s: -1 }>;
type Accel = Quantity<{ m: 1; s: -2 }>;
type Mass = Quantity<{ kg: 1 }>;
type Energy = Quantity<{ kg: 1; m: 2; s: -2 }>;
type AngMom = Quantity<{ kg: 1; m: 2; s: -1 }>;
type GravParam = Quantity<{ m: 3; s: -2 }>;
type SpringK = Quantity<{ kg: 1; s: -2 }>;
type DampingC = Quantity<{ kg: 1; s: -1 }>;

const oneM = quantity("m", 1.0);
const oneS = quantity("s", 1.0);
const oneKg = quantity("kg", 1.0);

const metres = (v: number): Metres => quantity("m", v);
const seconds = (v: number): Seconds => quantity("s", v);
const speed = (v: number): Speed => quantity("m", v).per(oneS);
const mass = (v: number): Mass => quantity("kg", v);
const gravParam = (v: number): GravParam => oneM.times(oneM).times(oneM).per(oneS).per(oneS).scale(v);
const springK = (v: number): SpringK => oneKg.per(oneS).per(oneS).scale(v);
const dampingC = (v: number): DampingC => oneKg.per(oneS).scale(v);

const finiteOr = (x: number, fallback: number): number =>
  match(finite(x), { some: (s) => s.value, none: () => fallback });

const countFinite = (xs: List<number>): Int =>
  xs.fold(0, (acc, x) => match(finite(x), { some: (_) => acc + 1, none: () => acc }));

// ---- (a) 2-Body Kepler Planetary Orbit ----
type KeplerState = {
  readonly x: Metres;
  readonly y: Metres;
  readonly vx: Speed;
  readonly vy: Speed;
};

const keplerAccel = (x: Metres, y: Metres, mu: GravParam): { readonly ax: Accel; readonly ay: Accel } => {
  const r2 = x.times(x).add(y.times(y));
  const r = metres(r2.value().sqrt());
  const invR3 = mu.per(r2.times(r));
  return {
    ax: invR3.times(x).scale(-1.0),
    ay: invR3.times(y).scale(-1.0),
  };
};

const keplerEnergy = (s: KeplerState, m: Mass, mu: GravParam): Energy => {
  const v2 = s.vx.times(s.vx).add(s.vy.times(s.vy));
  const kinetic: Energy = m.times(v2).scale(0.5);
  const r = metres(s.x.times(s.x).add(s.y.times(s.y)).value().sqrt());
  const potential: Energy = m.times(mu).per(r).scale(-1.0);
  return kinetic.add(potential);
};

const keplerAngMom = (s: KeplerState, m: Mass): AngMom =>
  m.times(s.x.times(s.vy).sub(s.y.times(s.vx)));

const keplerStep = (s: KeplerState, mu: GravParam, dt: Seconds): KeplerState => {
  const halfDt = dt.scale(0.5);
  const a1 = keplerAccel(s.x, s.y, mu);
  const x2 = s.x.add(s.vx.times(halfDt));
  const y2 = s.y.add(s.vy.times(halfDt));
  const vx2 = s.vx.add(a1.ax.times(halfDt));
  const vy2 = s.vy.add(a1.ay.times(halfDt));

  const a2 = keplerAccel(x2, y2, mu);
  const x3 = s.x.add(vx2.times(halfDt));
  const y3 = s.y.add(vy2.times(halfDt));
  const vx3 = s.vx.add(a2.ax.times(halfDt));
  const vy3 = s.vy.add(a2.ay.times(halfDt));

  const a3 = keplerAccel(x3, y3, mu);
  const x4 = s.x.add(vx3.times(dt));
  const y4 = s.y.add(vy3.times(dt));
  const vx4 = s.vx.add(a3.ax.times(dt));
  const vy4 = s.vy.add(a3.ay.times(dt));

  const a4 = keplerAccel(x4, y4, mu);
  const dx = s.vx.add(vx2.scale(2.0)).add(vx3.scale(2.0)).add(vx4).times(dt).scale(1.0 / 6.0);
  const dy = s.vy.add(vy2.scale(2.0)).add(vy3.scale(2.0)).add(vy4).times(dt).scale(1.0 / 6.0);
  const dvx = a1.ax.add(a2.ax.scale(2.0)).add(a3.ax.scale(2.0)).add(a4.ax).times(dt).scale(1.0 / 6.0);
  const dvy = a1.ay.add(a2.ay.scale(2.0)).add(a3.ay.scale(2.0)).add(a4.ay).times(dt).scale(1.0 / 6.0);
  return { x: s.x.add(dx), y: s.y.add(dy), vx: s.vx.add(dvx), vy: s.vy.add(dvy) };
};

const runKepler = (s: KeplerState, mu: GravParam, dt: Seconds, steps: Int): KeplerState =>
  steps <= 0 ? s : runKepler(keplerStep(s, mu, dt), mu, dt, steps - 1);

// ---- (b) Coupled Damped Harmonic Oscillators ----
type OscState = {
  readonly x1: Metres;
  readonly v1: Speed;
  readonly x2: Metres;
  readonly v2: Speed;
};

type OscParams = {
  readonly m1: Mass;
  readonly m2: Mass;
  readonly k1: SpringK;
  readonly k2: SpringK;
  readonly kc: SpringK;
  readonly c1: DampingC;
  readonly c2: DampingC;
};

const oscAccel = (x1: Metres, v1: Speed, x2: Metres, v2: Speed, p: OscParams): { readonly a1: Accel; readonly a2: Accel } => {
  const diff = x2.sub(x1);
  const f1 = p.kc.times(diff).sub(p.k1.times(x1)).sub(p.c1.times(v1));
  const f2 = p.k2.times(x2).scale(-1.0).sub(p.kc.times(diff)).sub(p.c2.times(v2));
  return { a1: f1.per(p.m1), a2: f2.per(p.m2) };
};

const oscEnergy = (s: OscState, p: OscParams): Energy => {
  const ke1: Energy = p.m1.times(s.v1.times(s.v1)).scale(0.5);
  const ke2: Energy = p.m2.times(s.v2.times(s.v2)).scale(0.5);
  const pe1: Energy = p.k1.times(s.x1.times(s.x1)).scale(0.5);
  const pe2: Energy = p.k2.times(s.x2.times(s.x2)).scale(0.5);
  const dx = s.x2.sub(s.x1);
  const pec: Energy = p.kc.times(dx.times(dx)).scale(0.5);
  return ke1.add(ke2).add(pe1).add(pe2).add(pec);
};

const oscStep = (s: OscState, p: OscParams, dt: Seconds): OscState => {
  const halfDt = dt.scale(0.5);
  const a1 = oscAccel(s.x1, s.v1, s.x2, s.v2, p);
  const x1_2 = s.x1.add(s.v1.times(halfDt));
  const v1_2 = s.v1.add(a1.a1.times(halfDt));
  const x2_2 = s.x2.add(s.v2.times(halfDt));
  const v2_2 = s.v2.add(a1.a2.times(halfDt));

  const a2 = oscAccel(x1_2, v1_2, x2_2, v2_2, p);
  const x1_3 = s.x1.add(v1_2.times(halfDt));
  const v1_3 = s.v1.add(a2.a1.times(halfDt));
  const x2_3 = s.x2.add(v2_2.times(halfDt));
  const v2_3 = s.v2.add(a2.a2.times(halfDt));

  const a3 = oscAccel(x1_3, v1_3, x2_3, v2_3, p);
  const x1_4 = s.x1.add(v1_3.times(dt));
  const v1_4 = s.v1.add(a3.a1.times(dt));
  const x2_4 = s.x2.add(v2_3.times(dt));
  const v2_4 = s.v2.add(a3.a2.times(dt));

  const a4 = oscAccel(x1_4, v1_4, x2_4, v2_4, p);
  const dx1 = s.v1.add(v1_2.scale(2.0)).add(v1_3.scale(2.0)).add(v1_4).times(dt).scale(1.0 / 6.0);
  const dv1 = a1.a1.add(a2.a1.scale(2.0)).add(a3.a1.scale(2.0)).add(a4.a1).times(dt).scale(1.0 / 6.0);
  const dx2 = s.v2.add(v2_2.scale(2.0)).add(v2_3.scale(2.0)).add(v2_4).times(dt).scale(1.0 / 6.0);
  const dv2 = a1.a2.add(a2.a2.scale(2.0)).add(a3.a2.scale(2.0)).add(a4.a2).times(dt).scale(1.0 / 6.0);
  return { x1: s.x1.add(dx1), v1: s.v1.add(dv1), x2: s.x2.add(dx2), v2: s.v2.add(dv2) };
};

const runOsc = (s: OscState, p: OscParams, dt: Seconds, steps: Int): OscState =>
  steps <= 0 ? s : runOsc(oscStep(s, p, dt), p, dt, steps - 1);

// ---- (c) Lotka-Volterra Predator-Prey System ----
type LvState = { readonly u: number; readonly v: number };
type LvParams = { readonly alpha: number; readonly beta: number; readonly delta: number; readonly gamma: number };

const lvInvariant = (s: LvState, p: LvParams): number =>
  p.delta * s.u - p.gamma * s.u.log() + p.beta * s.v - p.alpha * s.v.log();

const lvStep = (s: LvState, p: LvParams, dt: number): LvState => {
  const half = 0.5 * dt;
  const du1 = p.alpha * s.u - p.beta * s.u * s.v;
  const dv1 = p.delta * s.u * s.v - p.gamma * s.v;

  const u2 = s.u + half * du1;
  const v2 = s.v + half * dv1;
  const du2 = p.alpha * u2 - p.beta * u2 * v2;
  const dv2 = p.delta * u2 * v2 - p.gamma * v2;

  const u3 = s.u + half * du2;
  const v3 = s.v + half * dv2;
  const du3 = p.alpha * u3 - p.beta * u3 * v3;
  const dv3 = p.delta * u3 * v3 - p.gamma * v3;

  const u4 = s.u + dt * du3;
  const v4 = s.v + dt * dv3;
  const du4 = p.alpha * u4 - p.beta * u4 * v4;
  const dv4 = p.delta * u4 * v4 - p.gamma * v4;

  return {
    u: s.u + (dt / 6.0) * (du1 + 2.0 * du2 + 2.0 * du3 + du4),
    v: s.v + (dt / 6.0) * (dv1 + 2.0 * dv2 + 2.0 * dv3 + dv4),
  };
};

const runLv = (s: LvState, p: LvParams, dt: number, steps: Int): LvState =>
  steps <= 0 ? s : runLv(lvStep(s, p, dt), p, dt, steps - 1);

// Run an ensemble of trajectories (each integrating 20k Kepler, 20k Oscillator, 10k Lotka-Volterra)
type Totals = {
  readonly kXSum: number;
  readonly kYSum: number;
  readonly kEDriftMax: number;
  readonly kLDriftMax: number;
  readonly oX1Sum: number;
  readonly oX2Sum: number;
  readonly oERatioSum: number;
  readonly lvUSum: number;
  readonly lvVSum: number;
  readonly lvInvDriftMax: number;
  readonly finiteCount: Int;
};

const runEnsemble = (idx: Int, count: Int, acc: Totals): Totals =>
  match(idx >= count)
    .case(true, () => acc)
    .case(false, () => {
      const fi = idx.toFloat();
      const dt = seconds(0.002);

      // (a) Kepler 20,000 RK4 steps
      const mPlanet = mass(2.5 + 0.1 * fi);
      const mu = gravParam(1.0 + 0.02 * fi);
      const k0: KeplerState = {
        x: metres(1.0),
        y: metres(0.0),
        vx: speed(0.0),
        vy: speed(1.15 + 0.015 * fi),
      };
      const kE0 = keplerEnergy(k0, mPlanet, mu);
      const kL0 = keplerAngMom(k0, mPlanet);
      const kf = runKepler(k0, mu, dt, 20000);
      const kEf = keplerEnergy(kf, mPlanet, mu);
      const kLf = keplerAngMom(kf, mPlanet);
      const kEDrift = ratio(kEf.sub(kE0).per(kE0)).abs();
      const kLDrift = ratio(kLf.sub(kL0).per(kL0)).abs();

      // (b) Coupled damped harmonic oscillators 20,000 RK4 steps
      const op: OscParams = {
        m1: mass(1.5 + 0.05 * fi),
        m2: mass(2.0 + 0.04 * fi),
        k1: springK(4.0 + 0.1 * fi),
        k2: springK(3.0 + 0.08 * fi),
        kc: springK(1.2),
        c1: dampingC(0.03),
        c2: dampingC(0.02),
      };
      const o0: OscState = {
        x1: metres(1.0),
        v1: speed(0.0),
        x2: metres(-0.5),
        v2: speed(0.4 + 0.02 * fi),
      };
      const oE0 = oscEnergy(o0, op);
      const of = runOsc(o0, op, dt, 20000);
      const oEf = oscEnergy(of, op);
      const oERatio = ratio(oEf.per(oE0));

      // (c) Lotka-Volterra 10,000 RK4 steps
      const lvp: LvParams = {
        alpha: 1.1 + 0.01 * fi,
        beta: 0.4,
        delta: 0.1,
        gamma: 0.4 + 0.005 * fi,
      };
      const lv0: LvState = { u: 10.0 + 0.2 * fi, v: 5.0 };
      const inv0 = lvInvariant(lv0, lvp);
      const lvf = runLv(lv0, lvp, 0.002, 10000);
      const invf = lvInvariant(lvf, lvp);
      const lvDrift = ((invf - inv0) / inv0).abs();

      const checks = list(
        kf.x.value(), kf.y.value(), kEDrift, kLDrift,
        of.x1.value(), of.x2.value(), oERatio,
        lvf.u, lvf.v, lvDrift,
      );
      const okFin = countFinite(checks);

      return runEnsemble(idx + 1, count, {
        kXSum: acc.kXSum + finiteOr(kf.x.value(), 0.0),
        kYSum: acc.kYSum + finiteOr(kf.y.value(), 0.0),
        kEDriftMax: acc.kEDriftMax.max(kEDrift),
        kLDriftMax: acc.kLDriftMax.max(kLDrift),
        oX1Sum: acc.oX1Sum + finiteOr(of.x1.value(), 0.0),
        oX2Sum: acc.oX2Sum + finiteOr(of.x2.value(), 0.0),
        oERatioSum: acc.oERatioSum + finiteOr(oERatio, 0.0),
        lvUSum: acc.lvUSum + finiteOr(lvf.u, 0.0),
        lvVSum: acc.lvVSum + finiteOr(lvf.v, 0.0),
        lvInvDriftMax: acc.lvInvDriftMax.max(lvDrift),
        finiteCount: acc.finiteCount + okFin,
      });
    })
    .end();

const res = runEnsemble(0, 50, {
  kXSum: 0.0,
  kYSum: 0.0,
  kEDriftMax: 0.0,
  kLDriftMax: 0.0,
  oX1Sum: 0.0,
  oX2Sum: 0.0,
  oERatioSum: 0.0,
  lvUSum: 0.0,
  lvVSum: 0.0,
  lvInvDriftMax: 0.0,
  finiteCount: 0,
});

export const main: Main = print(
  `kepler_x=${res.kXSum.toFixed(6)}`,
  `kepler_y=${res.kYSum.toFixed(6)}`,
  `kepler_edrift=${res.kEDriftMax.toFixed(6)}`,
  `kepler_ldrift=${res.kLDriftMax.toFixed(6)}`,
  `osc_x1=${res.oX1Sum.toFixed(6)}`,
  `osc_x2=${res.oX2Sum.toFixed(6)}`,
  `osc_eratio=${res.oERatioSum.toFixed(6)}`,
  `lv_u=${res.lvUSum.toFixed(6)}`,
  `lv_v=${res.lvVSum.toFixed(6)}`,
  `lv_drift=${res.lvInvDriftMax.toFixed(6)}`,
  `finite=${res.finiteCount.show()}`,
);
