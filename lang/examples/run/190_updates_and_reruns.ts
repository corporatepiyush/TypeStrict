// Transactions that start again, `Ref.update`, fold starting values and IO loops.
const bump = (xs: List<Int>, i: Int): List<Int> => i < xs.len() ? bump(xs.set(i, xs.at(i) + 1), i + 1) : xs;
const sum = (xs: List<Int>): Int => xs.sum();
const loop = (xs: List<Int>, turns: Int): IO<List<Int>, never, "console"> =>
  turns === 0 ? pure(xs) : print("turn").andThen(() => loop(xs.set(turns, xs.at(turns) + 100), turns - 1));
const spell = (s: string, n: Int): IO<string> =>
  n === 0 ? pure(s) : pure(unit).andThen(() => spell(s + "x", n - 1));
const gather = (d: Dict<Int, Int>, n: Int): IO<Dict<Int, Int>> =>
  n === 0 ? pure(d) : pure(unit).andThen(() => gather(d.set(n, d.size() + 1), n - 1));

export const main: Main = Do(function* () {
  const base = bump(range(0, 2000), 0);
  const counted = loop(base, 3).map(sum);
  const a = yield* counted;
  const b = yield* counted;
  yield* print(a.show(), b.show(), sum(base).show());
  const word = spell("", 5);
  const w1 = yield* word;
  const w2 = yield* word;
  yield* print(w1, w2);
  const start = dict<Int, Int>().set(0, 1);
  const built = gather(start, 4).map((d) => d.size() * 100 + d.get(1).orElse(0));
  const g1 = yield* built;
  const g2 = yield* built;
  yield* print(g1.show(), g2.show(), start.size().show());

  // a value read before an update is still what it was
  const cell = yield* atomically(ref(base));
  const before = yield* atomically(cell.read());
  yield* atomically(cell.update((xs) => bump(xs, 0)));
  const between = yield* atomically(cell.read());
  yield* atomically(cell.update((xs) => bump(xs, 0)));
  const after = yield* atomically(cell.read());
  yield* print(sum(before).show(), sum(between).show(), sum(after).show(), sum(base).show());

  // a transaction that waits runs again from the start
  const gate = yield* atomically(ref<boolean>(false));
  const out = yield* atomically(ref(0));
  yield* scoped((s) => Do(function* () {
    const waiting = yield* s.fork(atomically(Do(function* () {
      const mine = bump(base, 0);
      const open = yield* gate.read();
      yield* out.write(sum(mine));
      return yield* open ? done(sum(mine)) : retry<Int>();
    })));
    yield* sleep(20);
    yield* atomically(gate.write(true));
    const got = yield* waiting.join();
    const written = yield* atomically(out.read());
    return yield* print(got.show(), written.show(), sum(base).show());
  }));

  // the same starting value for two folds
  const folded = range(0, 3).fold(base, (acc, i) => acc.set(i, 0));
  const refolded = range(0, 3).fold(base, (acc, i) => acc.set(i + 3, 0));
  yield* print(sum(folded).show(), sum(refolded).show(), sum(base).show());
  const each = range(0, 4).map((i) => sum(bump(base, i)));
  return yield* print(each.sum().show(), sum(base).show());
}).recover((e) => print("closed"));
