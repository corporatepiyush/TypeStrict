// Producers and consumers over channels, all inside one scope.
type Job = { id: Int; size: Int };
type Done = { id: Int; cost: Int };
const produce = (jobs: Channel<Job>, n: Int): IO<Unit, never, "task"> =>
  forEach(range(0, n), (i) => jobs.send({ id: i, size: i % 7 + 1 }))
    .andThen(() => jobs.close())
    .recover(() => pure(unit));
const work = (jobs: Channel<Job>, results: Channel<Done>): IO<Unit, never, "task"> =>
  jobs.receive().andThen((next) => match(next, {
    none: () => pure(unit),
    some: (j) => results.send({ id: j.value.id, cost: j.value.size * j.value.size })
      .recover(() => pure(unit))
      .andThen(() => work(jobs, results)),
  }));
const collectAll = (results: Channel<Done>, left: Int, total: Int): IO<Int, never, "task"> =>
  left <= 0 ? pure(total) : results.receive().andThen((r) => match(r, {
    none: () => pure(total),
    some: (d) => collectAll(results, left - 1, total + d.value.cost),
  }));
export const main: Main = channel<Job>(8).andThen((jobs) => channel<Done>(8).andThen((results) =>
  scoped((s) => s.fork(produce(jobs, 500))
    .andThen(() => forEach(range(0, 4), () => s.fork(work(jobs, results))))
    .andThen(() => collectAll(results, 500, 0)))))
  .andThen((total) => print(total.show()));
