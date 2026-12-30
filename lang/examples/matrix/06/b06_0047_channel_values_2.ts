export const main: Main = Do(function* () {
const ch = yield* channel<Option<Int>>(2);
yield* ch.send(some(1)).recover((_) => pure(unit));
yield* ch.send(none()).recover((_) => pure(unit));
yield* ch.close();
const a = yield* ch.receive();
const b = yield* ch.receive();
const c = yield* ch.receive();
const d = yield* ch.send(some(1)).attempt();
  yield* print(show(a));
  yield* print(show(b));
  yield* print(show(c));
  return yield* print(show(d));
});
