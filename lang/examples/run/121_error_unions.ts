type Oops = { tag: "boom"; why: string };
const risky = (b: boolean): IO<Int, Oops> => b ? pure(1) : fail<Oops>({ tag: "boom", why: "no" });
export const main: Main = risky(false).andThen((n) => print(n.show())).recover((e) => print(match(e, { boom: (x) => x.why })))
  .andThen(() => risky(true).attempt()).andThen((r) => print(match(r, { ok: (v) => v.value.show(), err: (e) => e.error.why })))
  .andThen(() => forEach(range(0, 3), (i) => print(i.show())).map(() => unit))
  .andThen(() => both(pure("a"), pure(2))).andThen(({ first, second }) => print(first, second.show()));
