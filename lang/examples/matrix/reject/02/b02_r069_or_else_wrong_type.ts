// expect: expected `Int`, but this is `string`
export const main: Main = print(some(1).orElse("x"));
