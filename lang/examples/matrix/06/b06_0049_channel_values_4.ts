export const main: Main = Do(function* () {
const ch = yield* channel<[Int, string]>(2);
yield* ch.send([1, "a"]).recover((_) => pure(unit));
yield* ch.send([2, "b"]).recover((_) => pure(unit));
yield* ch.close();
const a = yield* ch.receive();
const b = yield* ch.receive();
const c = yield* ch.receive();
const d = yield* ch.send([1, "a"]).attempt();
  yield* print(show(a));
  yield* print(show(b));
  yield* print(show(c));
  return yield* print(show(d));
});
