// expect: only plain data may leave a scope: this result could still reach a handle or run work
const all = Do(function* () {
  const w = yield* reading("a", (f) => pure(f.readText()));
  const t = yield* w;
  return yield* print(t);
});
export const main: Main = all.recover((e) => print(e.tag));
