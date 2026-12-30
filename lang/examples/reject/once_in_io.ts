// expect: cannot be stored
const spend = (t: Once<Int>): Int => t.take();
const job = (t: Once<Int>): IO<Unit, never, "console"> => pure(t).andThen((u) => print(spend(u).show()));
const twice = (j: IO<Unit, never, "console">): IO<Unit, never, "console"> => j.andThen(() => j);
export const main: Main = twice(job(once(1)));
