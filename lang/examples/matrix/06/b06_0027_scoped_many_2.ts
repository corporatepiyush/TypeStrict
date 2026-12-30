type Bad = { tag: "bad"; n: Int };
const step = (n: Int): IO<Int, Bad, never> => n >= 0 ? pure(n) : fail({ tag: "bad", n });
const run = (xs: List<Int>): IO<List<Int>, Bad, "task"> => scoped((s) => Do(function* () {
  const fibers = yield* forEach(xs, (x) => s.fork(step(x * x)));
  return yield* forEach(fibers, (f) => f.join());
}));
export const main: Main = Do(function* () {
const a = yield* run(list<Int>(99, 10)).recover((_) => pure(list<Int>()));
const b = yield* run(list<Int>(99, 10)).map((l) => l.sum()).recover((_) => pure(-1));
const c = yield* run(list<Int>(99, 10)).attempt();
  yield* print(show(a));
  yield* print(b);
  return yield* print(show(c));
});
