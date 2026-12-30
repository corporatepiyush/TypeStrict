import { quantity, Quantity } from "std/units";
const speed = (d: Quantity<{ readonly m: 1 }>, t: Quantity<{ readonly s: 1 }>): Quantity<{ readonly m: 1; readonly s: -1 }> => d.per(t);
const far = (v: Quantity<{ readonly m: 1; readonly s: -1 }>, t: Quantity<{ readonly s: 1 }>): Quantity<{ readonly m: 1 }> => v.times(t);
export const main: Main = Do(function* () {
const d = quantity("m", 13.0);
const t = quantity("s", 5.0);
  yield* print(speed(d, t).value());
  yield* print(far(speed(d, t), t).value());
  return yield* print(far(speed(d, t), t).add(d).value());
});
