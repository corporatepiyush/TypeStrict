type R = { a: Int };
export const main: Main = Do(function* () {
const ch = yield* channel<R>(2);
yield* ch.send({ a: 1 }).recover((_) => pure(unit));
yield* ch.send({ a: 2 }).recover((_) => pure(unit));
yield* ch.close();
const a = yield* ch.receive();
const b = yield* ch.receive();
const c = yield* ch.receive();
const d = yield* ch.send({ a: 1 }).attempt();
  yield* print(show(a));
  yield* print(show(b));
  yield* print(show(c));
  return yield* print(show(d));
});
