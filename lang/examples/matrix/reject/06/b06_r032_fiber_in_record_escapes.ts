// expect: only plain data may leave a scope: this result could still reach a handle or run work
export const main: Main = Do(function* () {
const f = yield* scoped((s) => Do(function* () { const a = yield* s.fork(pure(1)); return { a }; }));
const v = yield* f.a.join();
return yield* print(v);
});
