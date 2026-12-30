const job = (ch: Channel<string>, ms: Natural, name: string): IO<Unit, { tag: "closed" }, "clock" | "task"> => sleep(ms).andThen(() => ch.send(name));
export const main: Main = channel<string>(10).andThen((ch) =>
    scoped((scope) => scope.fork(job(ch, 40, "second")).andThen(() => scope.fork(job(ch, 5, "first"))).map(() => unit))
      .andThen(() => ch.receive()).andThen((a) => ch.receive().andThen((b) => print(a.orElse("-"), b.orElse("-")))))
  .recover(() => print("closed"));
