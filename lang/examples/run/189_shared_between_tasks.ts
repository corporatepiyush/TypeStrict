// One value reaches two tasks or two names; neither sees what the other does with it.
const bump = (xs: List<Int>, i: Int): List<Int> => i < xs.len() ? bump(xs.set(i, xs.at(i) + 1), i + 1) : xs;
const tally = (d: Dict<Int, Int>, i: Int): Dict<Int, Int> =>
  i < 3000 ? tally(d.set(i % 97, d.get(i % 97).orElse(0) + 1), i + 1) : d;
type Box = { xs: List<Int>; d: Dict<Int, Int> };
const grow = (b: Box, i: Int): Box => i < b.xs.len() ? grow({ xs: b.xs.set(i, b.xs.at(i) + 1), d: b.d.set(i % 7, i) }, i + 1) : b;
const sum = (xs: List<Int>): Int => xs.sum();
const total = (d: Dict<Int, Int>): Int => range(0, 100).fold(0, (t, k) => t + d.get(k).orElse(0));
const show = (b: Box): string => `${sum(b.xs)}/${total(b.d)}`;

const reader = (inbox: Channel<Box>): IO<string, { tag: "closed" }, "task"> =>
  inbox.receive().map((m) => match(m, { some: (v) => show(grow(v.value, 0)), none: () => "none" }));

export const main: Main = Do(function* () {
  const made: Box = { xs: bump(range(0, 2000), 0), d: tally(dict(), 0) };
  const source: IO<Box> = pure(made);
  const one = yield* source;
  const two = yield* source;
  const grown = grow(one, 0);
  yield* print(show(made), show(grown), show(two), show(grow(two, 0)), show(made));

  yield* scoped((s) => Do(function* () {
    const inbox = yield* channel<Box>(4);
    const r1 = yield* s.fork(reader(inbox));
    const r2 = yield* s.fork(reader(inbox));
    const kept = grow(made, 0);
    yield* inbox.send(kept);
    yield* inbox.send(kept);
    const again = grow(kept, 0);
    const a = yield* r1.join();
    const b = yield* r2.join();
    return yield* print(a, b, show(again), show(kept), show(made));
  }));

  yield* scoped((s) => Do(function* () {
    const f = yield* s.fork(pure(made).map((b) => grow(b, 0)));
    const x = yield* f.join();
    const y = yield* f.join();
    const gx = grow(x, 0);
    const gy = grow(y, 0);
    return yield* print(show(x), show(y), show(gx), show(gy), show(made));
  }));

  const boxes = yield* parallel(range(0, 24), (i) => pure(made).map((b) => show(grow(b, 0))));
  yield* print(boxes.get(0).orElse(""), boxes.get(23).orElse(""), show(made));

  const pair = yield* both(pure(made).map((b) => show(grow(b, 0))), pure(made).map((b) => show(grow(grow(b, 0), 0))));
  return yield* print(pair.first, pair.second, show(made));
}).recover((e) => print("closed"));
