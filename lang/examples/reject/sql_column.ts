// expect: in this SQL: unknown column emial
import { database } from "std/sql";
type DB = { users: { name: string } };
export const q = database<DB>("u").query("SELECT emial FROM users");
