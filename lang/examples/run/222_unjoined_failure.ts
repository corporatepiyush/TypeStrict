// A forked task's error is its joiner's; where nobody joins, it is written to standard error.
type E = { tag: "bad"; code: Int };
const work: IO<Int, E> = fail({ tag: "bad", code: 7 });
export const main: Main = scoped((s) => s.fork(work).andThen((_) => sleep(10))).andThen((_) => print("done"))
  .recover((_) => print("never"));
