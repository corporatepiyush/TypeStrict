import { secret, Secret } from "std/secrets";
const check = (s: Secret<string>, g: string): boolean => s.matches(g);
export const main: Main = Do(function* () {
const k = secret("é😀");
  yield* print(check(k, "é😀"));
  yield* print(check(k, "é😀!"));
  yield* print(check(k, "é"));
  yield* print(k.reveal("test"));
  yield* print(k.map((v) => v.length()).reveal("length"));
  return yield* print(k.map((v) => `${v}-${v}`).matches(k.reveal("again") + "-" + k.reveal("again")));
});
