type Oops = { tag: "negative"; value: Int };
const root = (n: Int): IO<Int, Oops> => n < 0 ? fail<Oops>({ tag: "negative", value: n }) : pure(n);
const run = (n: Int): IO<Unit, never, "console"> => root(n)
  .andThen((r) => print("got", r.show()))
  .recover((e) => match(e, { negative: (x) => print("negative", x.value.show()) }));
export const main: Main = run(4).andThen(() => run(-4));
