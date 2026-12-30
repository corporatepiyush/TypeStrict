// expect: only plain data can be stored: no handles and no unrun work
export const main: Main = Do(function* () {
yield* writing("a", (f) => Do(function* () {
  const c = yield* atomically(ref(f));
  const h = yield* atomically(c.read());
  return yield* h.write("x");
})).recover((_) => pure(unit));
return unit;
});
