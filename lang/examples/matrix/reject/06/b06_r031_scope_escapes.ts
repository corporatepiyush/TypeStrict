// expect: only plain data may leave a scope: this result could still reach a handle or run work
export const main: Main = Do(function* () {
const s = yield* scoped((s) => pure(s));
const f = yield* s.fork(pure(1));
const v = yield* f.join();
return yield* print(v);
});
