// Results, and options of unions, are compared and written like any other data.
type U = { tag: "a" } | { tag: "b"; n: Int };
type R = { r: Result<Int, string> };
const one = ok<Int, string>(1);
const same = (x: Option<U>, y: Option<U>): boolean => x === y;
const derived = derive<R>();
export const main: Main = print(
  one === ok<Int, string>(1), list(one) === list(ok<Int, string>(2)),
  same(none(), none()), same(some({ tag: "a" }), none()),
  show(list<Result<Int, string>>(one, err<string, Int>("e"))),
  show(some<U>({ tag: "b", n: 2 })),
  derived.show({ r: one }), derived.equals({ r: err("a") }, { r: err("a") }),
);
