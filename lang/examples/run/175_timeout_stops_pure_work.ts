// Every function is handed the context it runs in, so a `timeout` reaches a computation that
// does no input or output at all.
const spin = (n: Int): Int => n < 0 ? n : spin(n.addWrapping(1));
export const main: Main = timeout(30, pure(0).map((start) => spin(start)))
  .andThen((done) => print(done.map((n) => n.show()).orElse("stopped")));
