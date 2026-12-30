// A cell started with a literal holds any value of that kind.
export const main: Main = Do(function* () {
  const done = yield* atomically(ref(false));
  const label = yield* atomically(ref(""));
  yield* atomically(done.write(true));
  yield* atomically(label.write("now"));
  const d = yield* atomically(done.read());
  const l = yield* atomically(label.read());
  return yield* print(d, l);
});
