// expect: error:
export const main: Main = Do(function* () {
const x = yield* parallel(list(1), (n) => n);
return yield* print(x.len());
});
