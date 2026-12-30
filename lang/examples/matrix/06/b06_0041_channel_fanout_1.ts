const worker = (jobs: Channel<Int>, out: Channel<Int>): IO<Unit, never, "task"> =>
  jobs.receive().andThen((v) => match(v, { some: (s) => out.send(s.value * s.value).recover((_) => pure(unit)).andThen((_) => worker(jobs, out)), none: () => pure(unit) }));
const collectN = (ch: Channel<Int>, n: Int, acc: Int): IO<Int, never, "task"> =>
  n === 0 ? pure(acc) : ch.receive().andThen((v) => collectN(ch, n - 1, acc + v.orElse(0)));
export const main: Main = Do(function* () {
const total = yield* scoped((s) => Do(function* () { const jobs = yield* channel<Int>(40); const out = yield* channel<Int>(0); const ws = yield* forEach(range(0, 1), (_) => s.fork(worker(jobs, out))); const sent = yield* forEach(range(0, 40), (i) => jobs.send(i).recover((_) => pure(unit))); yield* jobs.close(); const total = yield* collectN(out, sent.len(), 0); ignore(yield* forEach(ws, (w) => w.join())); return total; }));
  return yield* print(total);
});
