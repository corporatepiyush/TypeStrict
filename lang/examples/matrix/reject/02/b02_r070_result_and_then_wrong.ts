// expect: expected `Result<unknown, unknown>`, but this is `Int`
export const main: Main = print(show(ok<Int, string>(1).andThen((x) => x + 1)));
