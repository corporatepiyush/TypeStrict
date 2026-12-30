// expect: invalid or unsupported Perl syntax: `(?=`
const r = regex("(?=a)a");
export const main: Main = print(show(r.parse("a")));
