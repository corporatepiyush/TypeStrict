export const main: Main = Do(function* () {
const c = yield* atomically(ref<List<Int>>(list<Int>()));
yield* atomically(c.update((l) => l.append(1)));
const v = yield* atomically(c.read());
yield* atomically(c.write(v));
const w = yield* atomically(c.read());
  yield* print(show(v));
  return yield* print(show(w));
});
