// expect: only plain data may leave a scope: this result could still reach a handle or run work
const all = Do(function* () {
  yield* writing("a", (f) => fail(f));
  return unit;
});
export const main: Main = all.recover((e) => print(1));
