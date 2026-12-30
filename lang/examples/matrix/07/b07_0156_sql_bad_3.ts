import { database } from "std/sql";
type User = { id: Int };
type DB = { users: User };
const db = database<DB>("db.json");
const all = Do(function* () {
  yield* writing("db.json", (f) => f.write("{\"users\": [{\"id\": \"x\"}]}"));
  const r = yield* db.query("SELECT * FROM users");
  return yield* print(r.len());
});
export const main: Main = all.recover((e) => print(e.tag));
