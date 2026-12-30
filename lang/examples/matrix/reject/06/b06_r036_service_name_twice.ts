// expect: "s" already names a newtype or service
type L = { n: Int };
const a = service<L, "s">("s");
const b = service<L, "s">("s");
export const main: Main = a.provide({ n: 1 }, b.use.andThen((l) => print(l.n)));
