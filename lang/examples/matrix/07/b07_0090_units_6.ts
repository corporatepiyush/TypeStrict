import { quantity, ratio } from "std/units";
export const main: Main = Do(function* () {
const x = quantity("a", -9.25);
const y = quantity("kg", 1.0);
  yield* print(x.value());
  yield* print(x.add(x).value());
  yield* print(x.sub(x).value());
  yield* print(x.scale(3.0).value());
  yield* print(x.times(y).value());
  yield* print(x.per(y).value());
  yield* print(x.per(y).times(y).add(x).value());
  yield* print(y.times(x).add(x.times(y)).value());
  yield* print(x.lt(x.scale(2.0)));
  yield* print(ratio(x.per(quantity("a", 8.0))));
  yield* print(x.times(y).per(y).sub(x).value());
  return yield* print(x.times(x).per(x.times(x)).value());
});
