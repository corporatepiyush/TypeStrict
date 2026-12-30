// expect: expected `Int`, but this is `string`
export const main: Main = print(show(dict<Int, Int>().get("a")));
