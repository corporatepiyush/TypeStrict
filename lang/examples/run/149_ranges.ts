// A range is a fact about an integer that later code can rely on: from a positive lower
// bound it is already a divisor and a duration.
type Percent = Between<0, 100>;
type Workers = Between<1, 64>;
const share = (total: Int, workers: Workers): Int => total / workers;
const bar = (p: Percent): string => join(range(0, p / 10).map((_) => "#"), "");
const draw = (n: Int): string => between<0, 100>(n).map(bar).orElse("out of range");
export const main: Main = Do(function* () {
  const workers = between<1, 64>(8);
  yield* print(workers.map((w) => share(1000, w).show()).orElse("no workers"), between<1, 64>(0).map((w) => w.show()).orElse("no workers"));
  yield* print(draw(70), draw(101), draw(-1));
  yield* match(workers, { some: (w) => sleep(w.value), none: () => pure(unit) });
  return unit;
});
