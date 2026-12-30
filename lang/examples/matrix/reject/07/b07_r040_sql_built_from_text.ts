// expect: in this SQL: the query must be a literal
import { database } from "std/sql";
type User = { id: Int; name: string };
type DB = { users: User };
const db = database<DB>("db.json");
const f = (t: string): IO<Unit, never, "fs" | "console"> => db.query("SELECT * FROM users WHERE name = " + t).map((r) => r.len()).andThen((n) => print(n)).recover((e) => print(e.tag));
export const main: Main = f("'a'");
