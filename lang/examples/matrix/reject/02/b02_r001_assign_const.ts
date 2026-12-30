// expect: assignment does not exist: values never change
export const main: Main = Do(function* () {
const x = yield* pure(1);
x = 2;
return yield* print(x);
});
