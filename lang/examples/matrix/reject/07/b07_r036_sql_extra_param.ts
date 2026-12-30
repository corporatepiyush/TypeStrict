// expect: wrong number of arguments: this takes 1, and 2 were given
import { database } from "std/sql";
type User = { id: Int; name: string };
type DB = { users: User };
const db = database<DB>("db.json");
export const main: Main = db.query("SELECT * FROM users", 1).map((r) => r.len()).andThen((n) => print(n)).recover((e) => print(e.tag));
