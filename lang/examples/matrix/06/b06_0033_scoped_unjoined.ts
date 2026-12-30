export const main: Main = Do(function* () {
const n = yield* scoped((s) => Do(function* () { ignore(yield* s.fork(sleep(5))); return 7; }));
  return yield* print(n);
});
