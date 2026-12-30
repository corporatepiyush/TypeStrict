// JS twin for rk4_ode_units.ts
function keplerEnergy(x, y, vx, vy, m, mu) {
  const r = Math.sqrt(x * x + y * y);
  return 0.5 * m * (vx * vx + vy * vy) - m * mu / r;
}

function keplerAngMom(x, y, vx, vy, m) {
  return m * (x * vy - y * vx);
}

function runKepler(x, y, vx, vy, mu, dt, steps) {
  const half = 0.5 * dt;
  const sixth = dt / 6.0;
  for (let s = 0; s < steps; s++) {
    let r2 = x * x + y * y;
    let invR3 = -mu / (r2 * Math.sqrt(r2));
    const ax1 = invR3 * x, ay1 = invR3 * y;

    const x2 = x + vx * half, y2 = y + vy * half;
    const vx2 = vx + ax1 * half, vy2 = vy + ay1 * half;
    r2 = x2 * x2 + y2 * y2;
    invR3 = -mu / (r2 * Math.sqrt(r2));
    const ax2 = invR3 * x2, ay2 = invR3 * y2;

    const x3 = x + vx2 * half, y3 = y + vy2 * half;
    const vx3 = vx + ax2 * half, vy3 = vy + ay2 * half;
    r2 = x3 * x3 + y3 * y3;
    invR3 = -mu / (r2 * Math.sqrt(r2));
    const ax3 = invR3 * x3, ay3 = invR3 * y3;

    const x4 = x + vx3 * dt, y4 = y + vy3 * dt;
    const vx4 = vx + ax3 * dt, vy4 = vy + ay3 * dt;
    r2 = x4 * x4 + y4 * y4;
    invR3 = -mu / (r2 * Math.sqrt(r2));
    const ax4 = invR3 * x4, ay4 = invR3 * y4;

    x += sixth * (vx + 2.0 * vx2 + 2.0 * vx3 + vx4);
    y += sixth * (vy + 2.0 * vy2 + 2.0 * vy3 + vy4);
    vx += sixth * (ax1 + 2.0 * ax2 + 2.0 * ax3 + ax4);
    vy += sixth * (ay1 + 2.0 * ay2 + 2.0 * ay3 + ay4);
  }
  return { x, y, vx, vy };
}

function oscEnergy(x1, v1, x2, v2, m1, m2, k1, k2, kc) {
  const dx = x2 - x1;
  return 0.5 * m1 * v1 * v1 + 0.5 * m2 * v2 * v2
    + 0.5 * k1 * x1 * x1 + 0.5 * k2 * x2 * x2 + 0.5 * kc * dx * dx;
}

function runOsc(x1, v1, x2, v2, m1, m2, k1, k2, kc, c1, c2, dt, steps) {
  const half = 0.5 * dt;
  const sixth = dt / 6.0;
  for (let s = 0; s < steps; s++) {
    let diff = x2 - x1;
    const a1_1 = (kc * diff - k1 * x1 - c1 * v1) / m1;
    const a2_1 = (-k2 * x2 - kc * diff - c2 * v2) / m2;

    const x1_2 = x1 + v1 * half, v1_2 = v1 + a1_1 * half;
    const x2_2 = x2 + v2 * half, v2_2 = v2 + a2_1 * half;
    diff = x2_2 - x1_2;
    const a1_2 = (kc * diff - k1 * x1_2 - c1 * v1_2) / m1;
    const a2_2 = (-k2 * x2_2 - kc * diff - c2 * v2_2) / m2;

    const x1_3 = x1 + v1_2 * half, v1_3 = v1 + a1_2 * half;
    const x2_3 = x2 + v2_2 * half, v2_3 = v2 + a2_2 * half;
    diff = x2_3 - x1_3;
    const a1_3 = (kc * diff - k1 * x1_3 - c1 * v1_3) / m1;
    const a2_3 = (-k2 * x2_3 - kc * diff - c2 * v2_3) / m2;

    const x1_4 = x1 + v1_3 * dt, v1_4 = v1 + a1_3 * dt;
    const x2_4 = x2 + v2_3 * dt, v2_4 = v2 + a2_3 * dt;
    diff = x2_4 - x1_4;
    const a1_4 = (kc * diff - k1 * x1_4 - c1 * v1_4) / m1;
    const a2_4 = (-k2 * x2_4 - kc * diff - c2 * v2_4) / m2;

    x1 += sixth * (v1 + 2.0 * v1_2 + 2.0 * v1_3 + v1_4);
    v1 += sixth * (a1_1 + 2.0 * a1_2 + 2.0 * a1_3 + a1_4);
    x2 += sixth * (v2 + 2.0 * v2_2 + 2.0 * v2_3 + v2_4);
    v2 += sixth * (a2_1 + 2.0 * a2_2 + 2.0 * a2_3 + a2_4);
  }
  return { x1, v1, x2, v2 };
}

function lvInvariant(u, v, alpha, beta, delta, gamma) {
  return delta * u - gamma * Math.log(u) + beta * v - alpha * Math.log(v);
}

function runLv(u, v, alpha, beta, delta, gamma, dt, steps) {
  const half = 0.5 * dt;
  const sixth = dt / 6.0;
  for (let s = 0; s < steps; s++) {
    const du1 = alpha * u - beta * u * v;
    const dv1 = delta * u * v - gamma * v;

    const u2 = u + half * du1, v2 = v + half * dv1;
    const du2 = alpha * u2 - beta * u2 * v2;
    const dv2 = delta * u2 * v2 - gamma * v2;

    const u3 = u + half * du2, v3 = v + half * dv2;
    const du3 = alpha * u3 - beta * u3 * v3;
    const dv3 = delta * u3 * v3 - gamma * v3;

    const u4 = u + dt * du3, v4 = v + dt * dv3;
    const du4 = alpha * u4 - beta * u4 * v4;
    const dv4 = delta * u4 * v4 - gamma * v4;

    u += sixth * (du1 + 2.0 * du2 + 2.0 * du3 + du4);
    v += sixth * (dv1 + 2.0 * dv2 + 2.0 * dv3 + dv4);
  }
  return { u, v };
}

let kXSum = 0.0, kYSum = 0.0, kEDriftMax = 0.0, kLDriftMax = 0.0;
let oX1Sum = 0.0, oX2Sum = 0.0, oERatioSum = 0.0;
let lvUSum = 0.0, lvVSum = 0.0, lvInvDriftMax = 0.0;
let finiteCount = 0;

for (let idx = 0; idx < 50; idx++) {
  const dt = 0.002;
  const mPlanet = 2.5 + 0.1 * idx;
  const mu = 1.0 + 0.02 * idx;
  const vy0 = 1.15 + 0.015 * idx;
  const kE0 = keplerEnergy(1.0, 0.0, 0.0, vy0, mPlanet, mu);
  const kL0 = keplerAngMom(1.0, 0.0, 0.0, vy0, mPlanet);
  const kf = runKepler(1.0, 0.0, 0.0, vy0, mu, dt, 20000);
  const kEf = keplerEnergy(kf.x, kf.y, kf.vx, kf.vy, mPlanet, mu);
  const kLf = keplerAngMom(kf.x, kf.y, kf.vx, kf.vy, mPlanet);
  const kEDrift = Math.abs((kEf - kE0) / kE0);
  const kLDrift = Math.abs((kLf - kL0) / kL0);

  const m1 = 1.5 + 0.05 * idx, m2 = 2.0 + 0.04 * idx;
  const k1 = 4.0 + 0.1 * idx, k2 = 3.0 + 0.08 * idx, kc = 1.2;
  const c1 = 0.03, c2 = 0.02;
  const v20 = 0.4 + 0.02 * idx;
  const oE0 = oscEnergy(1.0, 0.0, -0.5, v20, m1, m2, k1, k2, kc);
  const of = runOsc(1.0, 0.0, -0.5, v20, m1, m2, k1, k2, kc, c1, c2, dt, 20000);
  const oEf = oscEnergy(of.x1, of.v1, of.x2, of.v2, m1, m2, k1, k2, kc);
  const oERatio = oEf / oE0;

  const alpha = 1.1 + 0.01 * idx, beta = 0.4, delta = 0.1, gamma = 0.4 + 0.005 * idx;
  const u0 = 10.0 + 0.2 * idx, v0 = 5.0;
  const inv0 = lvInvariant(u0, v0, alpha, beta, delta, gamma);
  const lvf = runLv(u0, v0, alpha, beta, delta, gamma, dt, 10000);
  const invf = lvInvariant(lvf.u, lvf.v, alpha, beta, delta, gamma);
  const lvDrift = Math.abs((invf - inv0) / inv0);

  const checks = [kf.x, kf.y, kEDrift, kLDrift, of.x1, of.x2, oERatio, lvf.u, lvf.v, lvDrift];
  for (const v of checks) if (Number.isFinite(v)) finiteCount++;

  kXSum += Number.isFinite(kf.x) ? kf.x : 0.0;
  kYSum += Number.isFinite(kf.y) ? kf.y : 0.0;
  if (kEDrift > kEDriftMax) kEDriftMax = kEDrift;
  if (kLDrift > kLDriftMax) kLDriftMax = kLDrift;
  oX1Sum += Number.isFinite(of.x1) ? of.x1 : 0.0;
  oX2Sum += Number.isFinite(of.x2) ? of.x2 : 0.0;
  oERatioSum += Number.isFinite(oERatio) ? oERatio : 0.0;
  lvUSum += Number.isFinite(lvf.u) ? lvf.u : 0.0;
  lvVSum += Number.isFinite(lvf.v) ? lvf.v : 0.0;
  if (lvDrift > lvInvDriftMax) lvInvDriftMax = lvDrift;
}

console.log(
  `kepler_x=${kXSum.toFixed(6)}`,
  `kepler_y=${kYSum.toFixed(6)}`,
  `kepler_edrift=${kEDriftMax.toFixed(6)}`,
  `kepler_ldrift=${kLDriftMax.toFixed(6)}`,
  `osc_x1=${oX1Sum.toFixed(6)}`,
  `osc_x2=${oX2Sum.toFixed(6)}`,
  `osc_eratio=${oERatioSum.toFixed(6)}`,
  `lv_u=${lvUSum.toFixed(6)}`,
  `lv_v=${lvVSum.toFixed(6)}`,
  `lv_drift=${lvInvDriftMax.toFixed(6)}`,
  `finite=${finiteCount}`,
);
