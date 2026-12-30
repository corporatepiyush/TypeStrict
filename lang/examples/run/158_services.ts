// Services: what code needs shows in its effects, `provide` removes it, `main` accepts none.
type Log = { line: (text: string) => IO<Unit, never, "console"> };
type Store = { get: (key: string) => IO<Option<string>, never, "fs">; put: (key: string, value: string) => IO<Unit, never, "fs"> };
const log = service<Log, "log">("log");
const store = service<Store, "store">("store");

const remember = (key: string, value: string) => Do(function* () {
  const l = yield* log.use;
  const s = yield* store.use;
  yield* s.put(key, value);
  yield* l.line(`stored ${key}`);
  return unit;
});
const recall = (key: string) => Do(function* () {
  const s = yield* store.use;
  const found = yield* s.get(key);
  return found.orElse("(nothing)");
});
const program = remember("name", "ada").andThen((_) => recall("name")).andThen((v) => print(v));

const loud: Log = { line: (t) => print(t.toUpperCase()) };
const files: Store = {
  get: (key) => reading(key, (f) => f.readText()).map((t) => some(t)).recover((_) => pure(none<string>())),
  put: (key, value) => writing(key, (f) => f.write(value)).recover((_) => pure(unit)),
};
const quiet: Log = { line: (_) => pure(unit) };

export const main: Main = Do(function* () {
  yield* log.provide(loud, store.provide(files, program));
  // the same program, wired differently, and both at once
  yield* store.provide(files, log.provide(quiet, both(remember("a", "1"), log.provide(loud, remember("b", "2"))))).map((_) => unit);
  yield* store.provide(files, parallel(list("name", "a", "b"), recall)).andThen((all) => print(join(all, " ")));
  return unit;
});
