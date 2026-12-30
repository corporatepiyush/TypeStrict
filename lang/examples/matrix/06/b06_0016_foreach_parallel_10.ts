type Bad = { tag: "bad"; n: Int };
const step = (n: Int): IO<Int, Bad, never> => n >= 0 ? pure(n) : fail({ tag: "bad", n });
const all = Do(function* () {
  const a = yield* forEach(list<Int>(42, 27, 42, 22, 8, 29, 30, 28, 10, 42), (x) => step(x + 1));
  const b = yield* parallel(list<Int>(42, 27, 42, 22, 8, 29, 30, 28, 10, 42), (x) => step(x * 2));
  const c = yield* parallel(list<Int>(42, 27, 42, 22, 8, 29, 30, 28, 10, 42), (x) => sleep(1).map((_) => x));
  const d = yield* forEach(list<Int>(42, 27, 42, 22, 8, 29, 30, 28, 10, 42), (x) => print(`item ${x}`));
  const e = yield* forEach(list<Int>(42, 27, 42, 22, 8, 29, 30, 28, 10, 42), (x) => pure(x)).attempt();
  return yield* print(show(a), show(b), show(c), d.len(), show(e));
});
export const main: Main = all.recover((x) => print(x.n));
