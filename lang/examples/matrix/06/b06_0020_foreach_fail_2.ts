type Bad = { tag: "bad"; n: Int };
const step = (n: Int): IO<Int, Bad, never> => n >= 0 ? pure(n) : fail({ tag: "bad", n });
const all = Do(function* () {
  const a = yield* forEach(list<Int>(4, 5, -6), (x) => step(x).andThen((v) => print(`saw ${v}`).map((_) => v))).attempt();
  const b = yield* parallel(list<Int>(4, 5, -6), (x) => step(x)).attempt();
  return yield* print(show(a), show(b));
});
export const main: Main = all;
