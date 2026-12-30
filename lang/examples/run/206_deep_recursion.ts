// Recursion that is last runs in constant stack: generic, through `result` and `option`
// blocks, and between two generic functions.
const count = <T>(x: T, i: Int, total: Int): Int => i === 0 ? total : count(x, i - 1, total.addWrapping(i));
const even = <T>(x: T, i: Int): boolean => i === 0 ? true : odd(x, i - 1);
const odd = <T>(x: T, i: Int): boolean => i === 0 ? false : even(x, i - 1);
const half = (i: Int): Result<Int, string> => i === -1 ? err("no") : ok(i);
const walk = (i: Int, total: Int): Result<Int, string> => i === 0 ? ok(total) : Do(function* () {
  const x = yield* half(i);
  return yield* walk(i - 1, total.addWrapping(x));
});
const stops = (i: Int): Result<Int, string> => Do(function* () {
  const x = yield* half(i);
  return yield* stops(x - 1);
});
const present = (i: Int): Option<Int> => some(i);
const down = (i: Int, seen: List<Int>): Option<Int> => Do(function* () {
  const i = yield* present(seen.len());
  return yield* i === 100 ? some(i) : down(i, seen.append(i));
});
const ticks = <T>(x: T, i: Int): IO<Unit, never, "console"> => i === 0 ? print("ticked") : pure(i).andThen((n) => ticks(x, n - 1));
const shown = (r: Result<Int, string>): string => match(r, { ok: (o) => o.value.show(), err: (e) => e.error });
export const main: Main = ticks("t", 3000000).andThen(() => print(
  count("a", 20000000, 0).show(),
  `${even(true, 20000001)}`,
  shown(walk(20000000, 0)),
  shown(stops(20000000)),
  down(0, list()).orElse(-1).show(),
));
