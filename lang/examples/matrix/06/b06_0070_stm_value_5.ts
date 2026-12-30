export const main: Main = Do(function* () {
const c = yield* atomically(ref<[Int, Int]>([1, 2]));
yield* atomically(c.update(([a, b]) => [b, a]));
const v = yield* atomically(c.read());
yield* atomically(c.write(v));
const w = yield* atomically(c.read());
  yield* print(show(v));
  return yield* print(show(w));
});
