// expect: expected `Int`, but this is `string`
export const main: Main = print(show(dict<Int, Int>().set(1, "a")));
