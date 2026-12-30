export const main: Main = Do(function* () {
const r = yield* writing("/nonexistent/x", (f) => f.write("a")).attempt();
const tag = match(r, { ok: (_) => "ok", err: (e) => e.error.tag });
const there = yield* exists("absent").recover((_) => pure(true));
  yield* print(tag);
  return yield* print(there);
});
