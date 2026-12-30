export const main: Main = Do(function* () {
const c = yield* atomically(ref<Option<Int>>(none<Int>()));
yield* atomically(c.update((o) => some(o.orElse(1) + 1)));
const v = yield* atomically(c.read());
yield* atomically(c.write(v));
const w = yield* atomically(c.read());
  yield* print(show(v));
  return yield* print(show(w));
});
