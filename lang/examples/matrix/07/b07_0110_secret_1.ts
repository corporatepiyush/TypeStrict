import { secret, Secret } from "std/secrets";
const check = (s: Secret<string>, g: string): boolean => s.matches(g);
export const main: Main = Do(function* () {
const k = secret("hunter2");
  yield* print(check(k, "hunter2"));
  yield* print(check(k, "hunter2!"));
  yield* print(check(k, "hunter"));
  yield* print(k.reveal("test"));
  yield* print(k.map((v) => v.length()).reveal("length"));
  return yield* print(k.map((v) => `${v}-${v}`).matches(k.reveal("again") + "-" + k.reveal("again")));
});
