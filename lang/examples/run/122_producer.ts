const counter = (n: Int): IO<Unit, never, "console" | "task"> =>
  channel<Int>(4).andThen((ch) => scoped((s) =>
    s.fork(forEach(range(0, n), (i) => ch.send(i)).andThen(() => ch.close()).recover(() => pure(unit)))
      .andThen(() => drain(ch, 0)))).andThen((total) => print(total.show()));
const drain = (ch: Channel<Int>, acc: Int): IO<Int, never, "task"> => ch.receive().andThen((m) => match(m, { none: () => pure(acc), some: (v) => drain(ch, acc + v.value) }));
export const main: Main = counter(100);
