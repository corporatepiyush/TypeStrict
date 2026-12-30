type Users = { find: (id: Int) => IO<Option<string>, never, never> };
type Audit = { note: (text: string) => IO<Unit, never, "task"> };
const users = service<Users, "users">("users");
const audit = service<Audit, "audit">("audit");
type Unknown = { tag: "unknown"; id: Int };
const greet = (id: Int): IO<string, Unknown, Uses<"users", Users> | Uses<"audit", Audit> | "task"> => Do(function* () {
  const u = yield* users.use;
  const a = yield* audit.use;
  const found = yield* u.find(id);
  yield* a.note(`ask ${id}`);
  return yield* match(found, { some: (s) => pure(`hi ${s.value}`), none: () => fail({ tag: "unknown", id }) });
});
const all = Do(function* () {
  const table = dict<Int, string>().set(4, "ann").set(8, "bo").set(6, "bo").set(7, "é");
  const notes = yield* atomically(ref(list<string>()));
  const fake: Users = { find: (id) => pure(table.get(id)) };
  const recorder: Audit = { note: (text) => atomically(notes.update((l) => l.concat(list(text)))) };
  const said = yield* forEach(list<Int>(1, 7, 2, 5, 9), (id) => users.provide(fake, audit.provide(recorder, greet(id))).recover((e) => pure(`no ${e.id}`)));
  const log = yield* atomically(notes.read());
  yield* print(join(said, "|"));
  return yield* print(join(log, "|"));
});
export const main: Main = all;
