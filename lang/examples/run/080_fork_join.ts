const square = (n: Int): IO<Int> => pure(n * n);
export const main: Main = scoped((scope) => scope.fork(square(7))
    .andThen((a) => scope.fork(square(8)).andThen((b) => a.join().andThen((x) => b.join().map((y) => x + y)))))
  .andThen((total) => print(total.show()));
