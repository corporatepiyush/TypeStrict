// A step may stand inside an expression. The steps of a statement run first, left to right and
// inner before outer, and a failing one stops the rest.
const get = (n: Int): IO<Int, "too big", "console"> => Do(function* () {
  yield* print("get", n.show());
  return yield* n > 100 ? fail("too big") : pure(n);
});
export const main: Main = Do(function* () {
  const x = ((yield* get(1)) + (yield* get(2))) * (yield* get(yield* get(3)));
  yield* print(x.show(), (yield* get(4)).show());
  const never = (yield* get(101)) + (yield* get(5));
  yield* print(never.show());
  return unit;
}).recover((why) => print(why));
