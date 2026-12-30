// The types are correct; the run-time code returns something else. It still compiles.
import type { Row, Validate } from "./engine.ts";
type DB = { users: { id: number; name: string } };
function query<Q extends string>(_sql: Q & Validate<Q, DB>): Row<Q, DB>[] {
  return [{ wrong: true }] as unknown as Row<Q, DB>[];
}
console.log("name is", typeof query("SELECT name FROM users")[0]!.name);
export {};
