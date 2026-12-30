// A query built at run time cannot be analysed.
import { query } from "./db.ts";
const col: string = "name";
query(`SELECT ${col} FROM users`);
