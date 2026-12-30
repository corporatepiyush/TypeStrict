// expect: in this SQL: expected SELECT ... FROM ...
import { database } from "std/sql";
type User = { id: Int; name: string };
type DB = { users: User };
const db = database<DB>("db.json");
export const main: Main = db.query("DELETE FROM users").map((r) => r.len()).andThen((n) => print(n)).recover((e) => print(e.tag));
