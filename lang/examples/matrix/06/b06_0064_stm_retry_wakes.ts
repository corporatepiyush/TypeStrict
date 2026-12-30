export const main: Main = Do(function* () {
const c = yield* atomically(ref(0));
const got = yield* scoped((s) => Do(function* () { const w = yield* s.fork(atomically(c.read().andThen((n) => n === 0 ? retry<Int>() : done(n)))); yield* sleep(5); yield* atomically(c.write(42)); return yield* w.join(); }));
  return yield* print(got);
});
