// The result type is computed from the query string.
import { query } from "./db.ts";
const rows = query("SELECT name, age FROM users WHERE age > ? AND admin = true", 18);
const name: string = rows[0]!.name;
const age: number = rows[0]!.age;
// @ts-expect-error: id was not selected, so it is not in the row type
rows[0]!.id;
const posts = query("SELECT * FROM posts");
const title: string = posts[0]!.title;
console.log(JSON.stringify(rows), title, name, age);
