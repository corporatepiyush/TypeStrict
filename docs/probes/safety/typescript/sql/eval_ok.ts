// Each annotation is the exact answer; the file only type-checks if the types computed it.
import type { Run } from "./eval.ts";
import type { DB } from "./data.ts";
const over18: Run<"SELECT name FROM users WHERE age > 18", DB> = [{ name: "ada" }, { name: "cyd" }];
const under36: Run<"SELECT id, age FROM users WHERE age < 36", DB> = [{ id: 2, age: 9 }];
const both: Run<"SELECT name FROM users WHERE admin = true AND name = 'cyd'", DB> = [{ name: "cyd" }];
const none: Run<"SELECT name FROM users WHERE age > 100", DB> = [];
console.log("evaluated", over18.length, under36.length, both.length, none.length);
export {};
