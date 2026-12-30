const c = newtype<Int, "Even">("Even", (n) => n % 2 === 0);
const back = (v: Refined<Int, "Even">): Int => v.unwrap();
export const main: Main = Do(function* () {
  yield* print(show(c.parse(0)));
  yield* print(show(c.parse(0).map(back)));
  yield* print(show(c.parse(1)));
  yield* print(show(c.parse(1).map(back)));
  yield* print(show(c.parse(2)));
  yield* print(show(c.parse(2).map(back)));
  yield* print(show(c.parse(-3)));
  yield* print(show(c.parse(-3).map(back)));
  yield* print(show(c.parse(-4)));
  yield* print(show(c.parse(-4).map(back)));
  yield* print(show(somes(list(c.parse(0), c.parse(1), c.parse(2), c.parse(-3), c.parse(-4))).map(back)));
  return yield* print(c.parse(0) === c.parse(0));
});
