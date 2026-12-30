// A parameter of the wrong type.
import { query } from "./db.ts";
query("SELECT name FROM users WHERE age > ?", "18");
