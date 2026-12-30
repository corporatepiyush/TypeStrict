// expect: in this SQL: type mismatch: id = 'a'
import { database } from "std/sql";
type User = { id: Int; name: string };
type DB = { users: User };
const db = database<DB>("db.json");
export const main: Main = db.query("SELECT * FROM users WHERE id = 'a'").map((r) => r.len()).andThen((n) => print(n)).recover((e) => print(e.tag));
