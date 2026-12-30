const c = newtype<number, "Low">("Low", (x) => x < 0.5);
const back = (v: Refined<number, "Low">): number => v.unwrap();
export const main: Main = Do(function* () {
  yield* print(show(c.parse(0.0)));
  yield* print(show(c.parse(0.0).map(back)));
  yield* print(show(c.parse(0.5)));
  yield* print(show(c.parse(0.5).map(back)));
  yield* print(show(c.parse(-1.5)));
  yield* print(show(c.parse(-1.5).map(back)));
  yield* print(show(c.parse(0.25)));
  yield* print(show(c.parse(0.25).map(back)));
  yield* print(show(somes(list(c.parse(0.0), c.parse(0.5), c.parse(-1.5), c.parse(0.25))).map(back)));
  return yield* print(c.parse(0.0) === c.parse(0.0));
});
