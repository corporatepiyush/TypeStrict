export const main: Main = Do(function* () {
const c = yield* atomically(ref<Dict<string, Int>>(dict<string, Int>()));
yield* atomically(c.update((d) => d.set("k", 1)));
const v = yield* atomically(c.read());
yield* atomically(c.write(v));
const w = yield* atomically(c.read());
  yield* print(show(v));
  return yield* print(show(w));
});
