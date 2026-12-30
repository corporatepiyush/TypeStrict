const consume = (ch: Channel<Int>, total: Int): IO<Int, never, "task" | "console"> =>
  ch.receive().andThen((next) => match(next, {
    none: () => pure(total),
    some: (v) => v.value % 50000 === 0
      ? print("at", v.value.show()).andThen(() => consume(ch, total + v.value))
      : consume(ch, total + v.value),
  }));
export const main: Main = channel<Int>(64).andThen((ch) => scoped((s) =>
  s.fork(forEach(range(0, 200000), (i) => ch.send(i)).andThen(() => ch.close()).recover(() => pure(unit)))
    .andThen(() => consume(ch, 0)))).andThen((t) => print(t.show()));
