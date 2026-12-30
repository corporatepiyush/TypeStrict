export const main: Main = Do(function* () {
const c = yield* atomically(ref<number>(1.5));
yield* atomically(c.update((x) => x * 2.0));
const v = yield* atomically(c.read());
yield* atomically(c.write(v));
const w = yield* atomically(c.read());
  yield* print(show(v));
  return yield* print(show(w));
});
