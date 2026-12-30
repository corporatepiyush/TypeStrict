const worker = (jobs: Channel<Int>, done_: Channel<Int>): IO<Unit, { tag: "closed" }, "task"> => jobs.receive().andThen((j) => match(j, {
  some: (s) => done_.send(s.value * 10).andThen(() => worker(jobs, done_)),
  none: () => pure(unit),
}));
const gather = (done_: Channel<Int>, left: Int, total: Int): IO<Int, never, "task"> =>
  left === 0 ? pure(total) : done_.receive().andThen((v) => gather(done_, left - 1, total + v.orElse(0)));
export const main: Main = Do(function* () {
  const jobs = yield* channel<Int>(100);
  const results = yield* channel<Int>(100);
  const total = yield* scoped((scope) => Do(function* () {
    ignore(yield* forEach(range(0, 4), () => scope.fork(worker(jobs, results))));
    ignore(yield* forEach(range(1, 21), (n) => jobs.send(n)));
    yield* jobs.close();
    return yield* gather(results, 20, 0);
  }));
  return yield* print(total.show());
}).recover(() => print("closed"));
