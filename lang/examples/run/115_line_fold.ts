export const main: Main = writing("log.txt", (f) => f.write("a\n").andThen(() => f.append("b\n")).andThen(() => f.append("c\n")))
  .andThen(() => foldLines("log.txt", 0, (n, line) => n + line.length()))
  .andThen((total) => print(total.show()))
  .andThen(() => exists("log.txt")).andThen((e) => print(e))
  .andThen(() => listFiles(".")).andThen((names) => print(join(names, ",")))
  .andThen(() => remove("log.txt")).andThen(() => exists("log.txt")).andThen((e) => print(e))
  .recover((e) => print(match(e, { notFound: () => "nf", denied: () => "d", io: (x) => x.reason })));
