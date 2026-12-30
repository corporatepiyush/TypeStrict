// Falling and orbiting, with dimensions checked: a speed cannot be added to a distance.
import { Quantity, quantity, ratio } from "std/units";
type Metres = Quantity<{ m: 1 }>;
type Seconds = Quantity<{ s: 1 }>;
type Speed = Quantity<{ m: 1; s: -1 }>;
type Acceleration = Quantity<{ m: 1; s: -2 }>;
const g: Acceleration = quantity("m", 9.81).per(quantity("s", 1)).per(quantity("s", 1));
const speedAt = (t: Seconds): Speed => g.times(t);
const fallen = (t: Seconds): Metres => g.times(t).times(t).scale(0.5);
const at = (s: number): string => {
  const t = quantity("s", s);
  return `${s}s: ${speedAt(t).value()} m/s, ${fallen(t).value()} m`;
};
export const main: Main = print(at(1), "|", at(2), "|", ratio(fallen(quantity("s", 2)).per(fallen(quantity("s", 1)))));
