// expect: error:
export const main: Main = Do(function* () {
const x = yield* some(1);
yield* print(x);
return unit;
});
