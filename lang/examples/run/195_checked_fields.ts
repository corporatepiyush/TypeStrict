// A schema written from a type runs the check of each checked field, at any depth.
import { Secret } from "std/secrets";
type Even = Refined<Int, "Even">;
type Line = { port: Refined<Int, "Port">; count: Even };
type Order = { id: Even; lines: List<Line>; key: Secret<string> };
export const even = newtype<Int, "Even">("Even", (n) => n % 2 === 0);
const show = (text: string): IO<string, never, "fs"> => writing("o.json", (f) => f.write(text))
  .andThen(() => reading("o.json", (f) => f.read()))
  .andThen((raw) => pure(match(schema<Order>().decode(raw), {
    ok: (o) => schema<Order>().encode(o.value),
    err: (e) => e.error.tag === "invalid" ? "invalid " + e.error.field : e.error.tag,
  })))
  .recover(() => pure("file error"));
export const main: Main = Do(function* () {
  const good = yield* show("{\"id\":2,\"lines\":[{\"port\":80,\"count\":4}],\"key\":\"k\"}");
  const odd = yield* show("{\"id\":3,\"lines\":[],\"key\":\"k\"}");
  const deep = yield* show("{\"id\":2,\"lines\":[{\"port\":80,\"count\":5}],\"key\":\"k\"}");
  const wide = yield* show("{\"id\":2,\"lines\":[{\"port\":70000,\"count\":4}],\"key\":\"k\"}");
  return yield* print(good, odd, deep, wide);
});
