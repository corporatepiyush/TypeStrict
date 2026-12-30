type Bad = { tag: "bad"; n: Int };
const step = (n: Int): IO<Int, Bad, never> => n >= 0 ? pure(n) : fail({ tag: "bad", n });
export const main: Main = Do(function* () {
const x = yield* both(step(-1), step(2)).attempt();
const y = yield* together({ left: step(-1), right: step(2), word: pure("w") }).attempt();
const z = yield* both(step(-1), step(2)).map((p) => p.first + p.second).recover((e) => pure(e.n));
  yield* print(show(x));
  yield* print(show(y));
  return yield* print(z);
});
