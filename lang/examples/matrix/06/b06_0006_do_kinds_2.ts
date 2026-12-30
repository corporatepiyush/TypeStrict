type Bad = { tag: "bad"; n: Int };
const step = (n: Int): IO<Int, Bad, never> => n >= 0 ? pure(n) : fail({ tag: "bad", n });
const check = (n: Int): Result<Int, Bad> => n >= 0 ? ok(n) : err({ tag: "bad", n });
const pos = (n: Int): Option<Int> => n >= 0 ? some(n) : none();
const all = Do(function* () {
  const r = Do(function* () { const x = yield* check(-1); const y = yield* check(-2); const z = yield* check(3); return x + y + z; });
  const o = Do(function* () { const x = yield* pos(-1); const y = yield* pos(-2); const z = yield* pos(3); return x + y + z; });
  const io = yield* Do(function* () {
    const x = yield* step(-1);
    yield* print("after first", x);
    const y = yield* step(-2);
    yield* print("after second", y);
    const z = yield* step(3);
    yield* print("after third", z);
    return x + y + z;
  }).attempt();
  return yield* print(show(r), show(o), show(io));
});
export const main: Main = all;
