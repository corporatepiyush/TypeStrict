type Bad = { tag: "bad"; n: Int };
const step = (n: Int): IO<Int, Bad, never> => n >= 0 ? pure(n) : fail({ tag: "bad", n });
export const main: Main = Do(function* () {
const r = yield* scoped((s) => Do(function* () { const x = yield* s.fork(step(3)); const y = yield* s.fork(step(-9)); const u = yield* x.join(); const v = yield* y.join(); return u + v; })).attempt();
const h = yield* scoped((s) => s.fork(step(3)).andThen((f) => f.join().attempt()));
  yield* print(show(r));
  return yield* print(show(h));
});
