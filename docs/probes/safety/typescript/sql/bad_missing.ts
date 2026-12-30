// A missing parameter.
import { query } from "./db.ts";
query("SELECT name FROM users WHERE age > ?");
