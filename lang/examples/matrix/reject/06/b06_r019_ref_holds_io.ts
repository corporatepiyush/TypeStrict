// expect: only plain data can be stored: no handles and no unrun work
export const main: Main = Do(function* () {
const c = yield* atomically(ref(print(1)));
const v = yield* atomically(c.read());
return yield* v;
});
