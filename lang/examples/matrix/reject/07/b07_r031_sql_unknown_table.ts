// expect: in this SQL: unknown table nope
import { database } from "std/sql";
type User = { id: Int; name: string };
type DB = { users: User };
const db = database<DB>("db.json");
export const main: Main = db.query("SELECT * FROM nope").map((r) => r.len()).andThen((n) => print(n)).recover((e) => print(e.tag));
