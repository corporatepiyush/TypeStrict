type Job = { id: Int; n: Int };
type Done = { id: Int; value: Int };
const fib = (n: Int, a: Int, b: Int): Int => n === 0 ? a : fib(n - 1, b, a + b);
const worker = (jobs: Channel<Job>, out: Channel<Done>, seen: Ref<Int>): IO<Unit, never, "task"> =>
  jobs.receive().andThen((got) => match(got, {
    none: () => pure(unit),
    some: (j) => atomically(seen.update((k) => k + 1))
      .andThen((_) => out.send({ id: j.value.id, value: fib(j.value.n, 0, 1) }).recover((_) => pure(unit)))
      .andThen((_) => worker(jobs, out, seen)),
  }));
const gather = (out: Channel<Done>, acc: Dict<Int, Int>): IO<Dict<Int, Int>, never, "task"> =>
  out.receive().andThen((got) => match(got, { none: () => pure(acc), some: (d) => gather(out, acc.set(d.value.id, d.value.value)) }));
const all = Do(function* () {
  const inputs = list<Int>(35, 30, 8, 3, 6, 1, 24, 22, 23, 7, 12, 37, 17, 36, 21, 11, 26, 32, 18, 31, 13, 10, 33, 1, 32, 35, 5, 5, 19, 23, 24, 39, 40, 12, 32, 28, 32, 13, 27, 1, 3, 31, 21, 29, 39, 31, 18, 38, 8, 37, 22, 13, 40, 15, 23, 27, 26, 30, 33, 37).enumerate().map((e) => ({ id: e.index, n: e.item }));
  const seen = yield* atomically(ref(0));
  const results = yield* scoped((s) => Do(function* () {
    const jobs = yield* channel<Job>(4);
    const out = yield* channel<Done>(4);
    const ws = yield* forEach(range(0, 1), (_) => s.fork(worker(jobs, out, seen)));
    const feeder = yield* s.fork(forEach(inputs, (j) => jobs.send(j).recover((_) => pure(unit))).andThen((_) => jobs.close()));
    const closer = yield* s.fork(feeder.join().andThen((_) => forEach(ws, (w) => w.join())).andThen((_) => out.close()));
    const results = yield* gather(out, dict<Int, Int>());
    yield* closer.join();
    return results;
  }));
  const count = yield* atomically(seen.read());
  yield* print(count, results.size());
  return yield* print(show(results.fold(list<Int>(), (acc, _k, v) => acc.concat(list(v)))));
});
export const main: Main = all;
