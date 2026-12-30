// expect: only plain data may leave a scope: this result could still reach a handle or run work
export const main: Main = Do(function* () {
const f = yield* reading("a", (f) => pure(f)).recover((_) => fail("x"));
return yield* f.readText().map((t) => ignore(t)).recover((_) => pure(unit));
});
