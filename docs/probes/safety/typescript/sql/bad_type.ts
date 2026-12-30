// A number column compared with a string.
import { query } from "./db.ts";
query("SELECT name FROM users WHERE age = 'old'");
