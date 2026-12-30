// Adding ranges adds their bounds in the type, so what was provably positive stays so.
type Small = Between<1, 60>;
const total = (a: Small, b: Small): Between<2, 120> => a.plus(b);
const share = (seconds: Between<2, 120>): Int => (3600) / seconds;
const wider = (d: Between<2, 120>): Between<0, 1000> => d.within<0, 1000>();
export const main: Main = print(Do(function* () {
  const a = yield* between<1, 60>(45);
  const b = yield* between<1, 60>(15);
  return `${total(a, b).show()} ${share(total(a, b)).show()} ${wider(total(a, b)).show()}`;
}).orElse("out of range"));
