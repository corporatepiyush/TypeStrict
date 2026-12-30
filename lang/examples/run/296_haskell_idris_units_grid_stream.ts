// Idris dimensional algebra (std/units) + shape-indexed Grid<3, 3> + Finite floats
// combined with extent-indexed Stream<T, "endless"|"finite"> and List compute kernels.
import { Quantity, quantity, ratio } from "std/units";

type Dist = Quantity<{ m: 1 }>;
type Time = Quantity<{ s: 1 }>;
type Vel = Quantity<{ m: 1; s: -1 }>;
type Acc = Quantity<{ m: 1; s: -2 }>;

const gravity: Acc = quantity("m", 9.8).per(quantity("s", 1)).per(quantity("s", 1));
const velAt = (t: Time): Vel => gravity.times(t);
const distAt = (t: Time): Dist => gravity.times(t).times(t).scale(0.5);

const a = gridOf(3, 3, (r, c) => (r * 3 + c + 1).toFloat());
const b = gridOf(3, 3, (r, c) => r === c ? 2.0 : 0.5);
const prod = a.mul(b).plus(a.transposed());

const times = iterate(1, (n) => n + 1).take(10);
const speeds = times.map((s) => velAt(quantity("s", s.toFloat())).value());
const running = speeds.scan(0.0, (acc, v) => acc + v).toList();
const finiteCheck = finite(prod.sum()).map((x) => x.toFixed(2)).orElse("nan");

const paired = countFrom(1)
  .filter((n) => n % 2 === 1, 10)
  .zip(iterate(2, (x) => x + 2))
  .take(5)
  .map((p) => (p.first * p.second).toFloat())
  .toList();

const ratioCheck = ratio(distAt(quantity("s", 4)).per(distAt(quantity("s", 2))));

export const main: Main = print(
  finiteCheck,
  prod.at(1, 2).orElse(0).toFixed(2),
  running.sum().toFixed(2),
  paired.sum().toFixed(1),
  paired.mean().orElse(0).toFixed(1),
  paired.runningSum().last().orElse(0).toFixed(1),
  ratioCheck.toFixed(1),
);
