// expect: only plain data may leave a scope: this result could still reach a handle or run work
const all = Do(function* () {
  const w = yield* writing("a", (f) => pure(list(f)));
  return yield* print(w.len());
});
export const main: Main = all.recover((e) => print(e.tag));
