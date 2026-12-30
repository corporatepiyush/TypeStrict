// expect: only plain data may leave a scope: this result could still reach a handle or run work
const all = Do(function* () {
  const w = yield* appending("a", (f) => pure(some(f)));
  return yield* match(w, { some: (s) => s.value.write("x"), none: () => pure(unit) });
});
export const main: Main = all.recover((e) => print(e.tag));
