const produce = (ch: Channel<Int>, i: Int): IO<Unit, { tag: "closed" }, "task"> =>
  i < 6 ? ch.send(i).andThen(() => produce(ch, i + 1)) : ch.close();
const consume = (ch: Channel<Int>, total: Int): IO<Int, never, "task"> => ch.receive().andThen((v) => match(v, {
  some: (s) => consume(ch, total + s.value),
  none: () => pure(total),
}));
export const main: Main = channel<Int>(0).andThen((ch) => scoped((scope) =>
    scope.fork(produce(ch, 1)).andThen(() => consume(ch, 0))))
  .andThen((total) => print("total", total.show()));
