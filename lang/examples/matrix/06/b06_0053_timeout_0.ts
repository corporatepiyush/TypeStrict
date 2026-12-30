type Bad = { tag: "bad"; n: Int };
const step = (n: Int): IO<Int, Bad, never> => n >= 0 ? pure(n) : fail({ tag: "bad", n });
export const main: Main = Do(function* () {
const a = yield* timeout(1000, pure(5));
const b = yield* timeout(1000, step(-1)).attempt();
  yield* print(show(a));
  return yield* print(show(b));
});
