// expect: error:
export const main: Main = Do(function* () {
const x = yield* forEach(list(1), (n) => yield* pure(n));
return yield* print(x.len());
});
