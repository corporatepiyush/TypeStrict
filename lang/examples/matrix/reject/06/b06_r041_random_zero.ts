// expect: zero is not allowed here
export const main: Main = Do(function* () {
const x = yield* randomBelow(0);
return yield* print(x);
});
