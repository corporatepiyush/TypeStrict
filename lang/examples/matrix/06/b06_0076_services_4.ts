type Store = { get: (key: Int) => IO<string, never, never>; scale: Int };
const store = service<Store, "store">("store");
type Log = { line: (t: string) => IO<Unit, never, "console"> };
const log = service<Log, "log">("log");
const work = (n: Int): IO<Int, never, Uses<"store", Store> | Uses<"log", Log> | "console"> => Do(function* () {
  const s = yield* store.use;
  const l = yield* log.use;
  const v = yield* s.get(n);
  yield* l.line(v);
  return n * s.scale;
});
const all = Do(function* () {
  const impl: Store = { get: (key) => pure(`key ${key}`), scale: 9 };
  const a = yield* store.provide(impl, log.provide({ line: (t) => print(`log: ${t}`) }, work(40)));
  const b = yield* log.provide({ line: (t) => print(`other: ${t}`) }, store.provide(impl, work(a)));
  return yield* print(a, b);
});
export const main: Main = all;
