export const main: Main = channel<string>(1)
  .andThen((ch) => ch.send("a").andThen(() => ch.close()).andThen(() => ch.receive())
    .andThen((first) => print(first.orElse("none")).andThen(() => ch.receive()))
    .andThen((second) => print(second.orElse("none")).andThen(() => ch.send("b"))))
  .recover(() => print("send after close refused"));
