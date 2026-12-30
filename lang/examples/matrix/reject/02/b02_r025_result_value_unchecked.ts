// expect: `Result<Int, string>` has no `value`
const f = (o: Result<Int, string>): Int => o.value;
export const main: Main = print(f(ok(1)));
