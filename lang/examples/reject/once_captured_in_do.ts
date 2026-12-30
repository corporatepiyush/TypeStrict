// expect: a function cannot capture the `Once` value
const bad = (tok: Once<Int>): IO<Int> => Do(function* () {
  const n = tok.take();
  return yield* pure(n);
});
export const main: Main = bad(once(7)).andThen((n) => print(n.show()));
