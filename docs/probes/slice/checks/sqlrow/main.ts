import { query } from "./db.ts";
export const rows = query("SELECT name, age FROM users WHERE age > ?", 18);
