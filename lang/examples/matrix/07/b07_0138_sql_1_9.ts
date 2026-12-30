import { database } from "std/sql";
type User = { id: Int; name: string; age: Int; on: boolean };
type DB = { users: User };
const db = database<DB>("db.json");
const all = Do(function* () {
  yield* writing("db.json", (f) => f.write("{\"users\": [{\"id\": 1, \"name\": \"é\", \"age\": 37, \"on\": true}]}"));
  const r = yield* db.query("SELECT name FROM users WHERE id > 2 AND id < 6 AND on = false");
  return yield* print(show(r), r.len());
});
export const main: Main = all.recover((e) => print(e.tag));
