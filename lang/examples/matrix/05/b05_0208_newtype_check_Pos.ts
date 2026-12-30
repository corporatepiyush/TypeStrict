const c = newtype<Int, "Pos">("Pos", (n) => n > 0);
const back = (v: Refined<Int, "Pos">): Int => v.unwrap();
export const main: Main = Do(function* () {
  yield* print(show(c.parse(0)));
  yield* print(show(c.parse(0).map(back)));
  yield* print(show(c.parse(1)));
  yield* print(show(c.parse(1).map(back)));
  yield* print(show(c.parse(-1)));
  yield* print(show(c.parse(-1).map(back)));
  yield* print(show(c.parse(100)));
  yield* print(show(c.parse(100).map(back)));
  yield* print(show(somes(list(c.parse(0), c.parse(1), c.parse(-1), c.parse(100))).map(back)));
  return yield* print(c.parse(1) === c.parse(1));
});
