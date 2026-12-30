// A task waiting for something that will never come is stopped when its scope fails. Before,
// the scope waited for it for ever.
const wait_ = (jobs: Channel<Int>): IO<Unit, never, "task"> => jobs.receive().andThen((_) => wait_(jobs));
export const main: Main = channel<Int>(1)
  .andThen((jobs) => scoped((s) => s.fork(wait_(jobs)).andThen((_) => fail("the body failed")).map((_) => unit)))
  .recover((why) => print(why));
