// expect: error:
export const main: Main = Do(function* () {
const c = yield* atomically(ref(1));
const v = yield* c.read();
return yield* print(v);
});
