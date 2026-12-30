// One cast switches the checking off.
import { query } from "./db.ts";
console.log(JSON.stringify(query("SELECT emial FROM users" as never)));
