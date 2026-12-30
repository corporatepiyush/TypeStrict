export const main: Main = Do(function* () {
const c = yield* atomically(ref(-5));
yield* parallel(range(0, 1000), (_) => atomically(c.update((n) => n + 1))).map((u) => ignore(u.len()));
const v = yield* atomically(c.read());
const w = yield* atomically(c.read().map((n) => n));
yield* forEach(range(0, 1000), (_) => atomically(c.update((n) => n + 1))).map((u) => ignore(u.len()));
const p = yield* atomically(c.read());
  yield* print(v);
  yield* print(w);
  return yield* print(p);
});
