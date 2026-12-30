// expect: the service `b` is used and nothing provides it
type L = { n: Int };
const a = service<L, "a">("a");
const b = service<L, "b">("b");
export const main: Main = a.provide({ n: 1 }, b.use.andThen((l) => print(l.n)));
