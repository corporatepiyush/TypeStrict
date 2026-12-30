import { database } from "std/sql";
type User = { id: Int; name: string; age: Int; on: boolean };
type DB = { users: User };
const db = database<DB>("db.json");
const all = Do(function* () {
  yield* writing("db.json", (f) => f.write("{\"users\": [{\"id\": 1, \"name\": \"é\", \"age\": 37, \"on\": true}]}"));
  const r = yield* db.query("SELECT id FROM users WHERE on = ? AND age > ?", false, 25);
  return yield* print(show(r), r.len());
});
export const main: Main = all.recover((e) => print(e.tag));
