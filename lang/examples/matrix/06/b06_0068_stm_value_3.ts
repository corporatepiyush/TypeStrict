type R = { n: Int };
export const main: Main = Do(function* () {
const c = yield* atomically(ref<R>({ n: 1 }));
yield* atomically(c.update((r) => ({ n: r.n * 5 })));
const v = yield* atomically(c.read());
yield* atomically(c.write(v));
const w = yield* atomically(c.read());
  yield* print(show(v));
  return yield* print(show(w));
});
