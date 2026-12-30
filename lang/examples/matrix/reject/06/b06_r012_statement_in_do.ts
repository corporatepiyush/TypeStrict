// expect: the `IO<Unit, never, "console">` here is dropped, so it never happens or is never read
export const main: Main = Do(function* () {
const x = yield* pure(1);
print(x);
return unit;
});
