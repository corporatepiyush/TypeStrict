// expect: a `match(v)` chain ends with
const open = match(1).case(0, (_) => "a");
export const main: Main = print(open.else((_) => "b"));
