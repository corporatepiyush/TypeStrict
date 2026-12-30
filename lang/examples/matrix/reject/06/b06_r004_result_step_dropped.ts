// expect: `main` must handle every error, and `Bad` can still happen
type Bad = { tag: "bad" };
const check = (n: Int): Result<Int, Bad> => ok(n);
export const main: Main = Do(function* () {
yield* print(1);
yield* check(1);
return unit;
});
