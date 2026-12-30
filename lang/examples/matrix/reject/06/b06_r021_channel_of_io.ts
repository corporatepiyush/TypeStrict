// expect: only plain data can be stored: no handles and no unrun work
export const main: Main = Do(function* () {
const c = yield* channel<IO<Int>>(1);
yield* c.close();
return unit;
});
