// expect: the group `a` is inside a repetition, which would keep only its last turn
const r = regex("((?<a>x),)*");
export const main: Main = print(show(r.parse("a")));
