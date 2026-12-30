// expect: only plain data may leave a scope: this result could still reach a handle or run work
const all = Do(function* () {
  const w = yield* writing("a", (f) => pure((s: string) => f.write(s)));
  return yield* w("x");
});
export const main: Main = all.recover((e) => print(e.tag));
