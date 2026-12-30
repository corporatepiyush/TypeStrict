// A number written as what an arm gives is an Int; an arm that declares its result gives that.
const pick = (o: Option<Int>): Natural => match(o, { some: (_): Natural => 3, none: (): Natural => 0 });
const small = (o: Option<Int>): Between<1, 10> => match(o)
  .case({ tag: "some" }, (_): Between<1, 10> => 2)
  .else((_): Between<1, 10> => 9);
const x = 2.5;
const n: Int = 4;
export const main: Main = print(pick(some(1)), pick(none()), small(some(1)), small(none()), -x, -n, !(x > 1.0));
