// expect: only plain data may leave a scope: this result could still reach a handle or run work
export const main: Main = Do(function* () {
const f = yield* scoped((s) => s.fork(pure(1)));
const v = yield* f.join();
return yield* print(v);
});
