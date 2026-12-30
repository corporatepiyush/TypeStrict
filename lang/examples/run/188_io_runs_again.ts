// An IO is a description: run twice, or on two tasks, it says the same thing both times,
// however the lists and dictionaries inside it are updated.
const bump = (xs: List<Int>, i: Int): List<Int> => i < xs.len() ? bump(xs.set(i, xs.at(i) + 1), i + 1) : xs;
const tally = (d: Dict<Int, Int>, i: Int): Dict<Int, Int> =>
  i < 2000 ? tally(d.set(i % 37, d.get(i % 37).orElse(0) + 1), i + 1) : d;
const shout = (s: string, i: Int): string => i < 50 ? shout(s + "x", i + 1) : s;
const global = range(0, 2000);
const loop = (xs: List<Int>, turns: Int): IO<List<Int>, never, "console"> =>
  turns === 0 ? pure(xs) : print("").andThen(() => loop(bump(xs, 0), turns - 1));
const quiet = (xs: List<Int>, turns: Int): IO<List<Int>> =>
  turns === 0 ? pure(xs) : pure(bump(xs, 0)).andThen((ys) => quiet(ys, turns - 1));
const sum = (xs: List<Int>): Int => xs.sum();

export const main: Main = Do(function* () {
  const base = range(0, 2000);
  const start = tally(dict(), 0);
  const work: IO<Int> = Do(function* () {
    const ys = bump(base, 0);
    const zs = bump(ys, 0);
    const gs = bump(global, 0);
    const d = tally(start, 0);
    return sum(ys) + sum(zs) + sum(gs) + d.get(0).orElse(0);
  });
  const looped = quiet(base, 5).map(sum);
  const a = yield* work;
  const b = yield* work;
  const c = yield* looped;
  const e = yield* looped;
  yield* print(a.show(), b.show(), c.show(), e.show(), sum(base).show(), sum(global).show());
  const many = yield* parallel(range(0, 16), (_) => work);
  const loops = yield* parallel(range(0, 16), (_) => looped);
  yield* print(many.sum().show(), loops.sum().show(), sum(base).show(), sum(global).show(), start.get(0).orElse(0).show());
  const forked = yield* scoped((s) => Do(function* () {
    const f = yield* s.fork(work);
    const g = yield* s.fork(looped);
    const mine = bump(base, 0);
    const x = yield* f.join();
    const y = yield* g.join();
    return sum(mine) + x + y;
  }));
  yield* print(forked.show(), sum(base).show());
  // what was sent or stored is what was there when it was sent
  const c1: Channel<List<Int>> = yield* channel<List<Int>>(4);
  const first = bump(base, 0);
  yield* c1.send(first);
  const second = bump(first, 0);
  const got = yield* c1.receive();
  yield* print(sum(second).show(), match(got, { some: (v) => sum(v.value), none: () => 0 }).show(), sum(first).show());
  const cell = yield* atomically(ref(base));
  const held = bump(base, 0);
  yield* atomically(cell.write(held));
  const later = bump(held, 0);
  const read = yield* atomically(cell.read());
  yield* print(sum(read).show(), sum(later).show(), sum(held).show());
  // many tasks updating one cell from what they read
  const counter = yield* atomically(ref(list(0, 0, 0)));
  ignore(yield* parallel(range(0, 200), (i) => atomically(counter.update((xs) => xs.set(i % 3, xs.at(i % 3) + 1)))));
  const counted = yield* atomically(counter.read());
  yield* print(sum(counted).show(), shout("", 0).length().show());
  return unit;
}).recover((e) => print("closed"));
