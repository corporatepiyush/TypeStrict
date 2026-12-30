// expect: `Pick<User, "id">` has no `name`
import { database } from "std/sql";
type User = { id: Int; name: string };
type DB = { users: User };
const db = database<DB>("db.json");
export const main: Main = db.query("SELECT id FROM users").map((r) => r.map((x) => x.name)).andThen((n) => print(n.len())).recover((e) => print(e.tag));
