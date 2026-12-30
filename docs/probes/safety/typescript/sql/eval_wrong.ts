// Control: a wrong answer must not type-check.
import type { Run } from "./eval.ts";
import type { DB } from "./data.ts";
const wrong: Run<"SELECT name FROM users WHERE age > 18", DB> = [{ name: "ada" }, { name: "bob" }];
export { wrong };
