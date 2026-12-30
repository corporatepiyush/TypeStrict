// expect: `main` must handle every error, and `Bad` can still happen
type Bad = { tag: "bad" };
const risky = (n: Int): IO<Int, Bad, never> => n > 0 ? pure(n) : fail({ tag: "bad" });
export const main: Main = Do(function* () {
const x = yield* risky(1);
return yield* print(x);
});
