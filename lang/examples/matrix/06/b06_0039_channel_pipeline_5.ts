const drain = (ch: Channel<Int>, acc: List<Int>): IO<List<Int>, never, "task"> =>
  ch.receive().andThen((v) => match(v, { some: (s) => drain(ch, acc.append(s.value).concat(list<Int>())), none: () => pure(acc) }));
const feed = (ch: Channel<Int>, n: Int): IO<Unit, never, "task"> => forEach(range(0, n), (i) => ch.send(i * 3).recover((_) => pure(unit))).andThen((_) => ch.close());
export const main: Main = Do(function* () {
const got = yield* scoped((s) => Do(function* () { const ch = yield* channel<Int>(100); const p = yield* s.fork(feed(ch, 500)); const got = yield* drain(ch, list<Int>()); yield* p.join(); return got; }));
  yield* print(got.len());
  yield* print(got.sum());
  return yield* print(show(got.take(4)));
});
