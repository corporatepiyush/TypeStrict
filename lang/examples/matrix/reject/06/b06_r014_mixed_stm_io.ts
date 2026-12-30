// expect: error:
export const main: Main = Do(function* () {
const c = yield* atomically(ref(1));
const t = yield* c.read();
yield* print(t);
return unit;
});
