import { database } from "std/sql";
type DB = { users: { name: string; age: Int; admin: boolean } };
const data = "{\"users\":[{\"name\":\"ada\",\"age\":36,\"admin\":true},{\"name\":\"bob\",\"age\":17,\"admin\":false},{\"name\":\"cyd\",\"age\":52,\"admin\":true}]}";
export const main: Main = writing("db.json", (f) => f.write(data))
  .andThen(() => database<DB>("db.json").query("SELECT name, age FROM users WHERE age > ? AND admin = true", 30))
  .andThen((rows) => print(join(rows.map((r) => r.name + ":" + r.age.show()), " ")))
  .recover(() => print("database error"));
