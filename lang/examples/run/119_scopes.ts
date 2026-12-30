export const main: Main = writing("a.txt", (w) => w.write("hi")
  .andThen(() => writing("b.txt", (v) => w.readText().andThen((t) => v.write(t))))
  .andThen(() => scoped((s) => s.fork(w.readText()).andThen((f) => f.join()).andThen((t) => print(t)))))
  .andThen(() => scoped((s) => forEach(list("x", "y"), (n) => s.fork(pure(n))).andThen((fibers) => forEach(fibers, (f) => f.join()).andThen((ns) => print(join(ns, " "))))).map(() => unit))
  .andThen(() => reading("b.txt", (f) => f.readText().andThen((t) => print(t)).map(() => list("data"))))
  .andThen((l) => print(join(l, ",")))
  .recover(() => print("err"));
