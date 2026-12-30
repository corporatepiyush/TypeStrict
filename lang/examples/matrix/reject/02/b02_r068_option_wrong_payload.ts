// expect: expected `Option<Int>`, but this is `Option<string>` (inside them, `string` is not `Int`)
const f = (o: Option<Int>): Int => o.orElse(0);
export const main: Main = print(f(some("s")));
