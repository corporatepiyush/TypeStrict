// expect: expected `Int`, but this is `string`
type L = { n: Int };
const s = service<L, "s">("s");
export const main: Main = s.provide({ n: "1" }, s.use.andThen((l) => print(l.n)));
