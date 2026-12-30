type Bad = { tag: "bad"; n: Int };
const step = (n: Int): IO<Int, Bad, never> => n >= 0 ? pure(n) : fail({ tag: "bad", n });
const check = (n: Int): Result<Int, Bad> => n >= 0 ? ok(n) : err({ tag: "bad", n });
type Missing = { tag: "missing"; what: string };
const find = (n: Int): Result<Int, Missing> => n >= 0 ? ok(n) : err({ tag: "missing", what: `m${n}` });
export const main: Main = Do(function* () {
const w = Do(function* () { const x = yield* step(-1); const y = yield* find(-2); return x * 10 + y; });
const r = yield* w.attempt();
const q = Do(function* () { const x = yield* check(-1); const y = yield* find(-2); return x * 10 + y; });
const tag = match(r, { ok: (_) => "fine", err: (e) => match(e.error, { bad: (_) => "bad", missing: (_) => "missing" }) });
  yield* print(show(r));
  yield* print(tag);
  return yield* print(show(q));
});
