// expect: a `yield*` stands where it is sure to run once: not in a branch of `?:`, after `&&` or `||`, or inside another function
export const main: Main = Do(function* () {
const x = yield* pure(1);
const y = x > 0 ? yield* pure(2) : 3;
return yield* print(y);
});
