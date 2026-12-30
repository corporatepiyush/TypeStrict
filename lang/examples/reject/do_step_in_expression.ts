// expect: a `yield*` stands where it is sure to run once
const pick = (b: boolean) => Do(function* () { return b ? yield* print("a") : unit; });
export const main: Main = pick(true);
