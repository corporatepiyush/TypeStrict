const c = newtype<boolean, "Flag">("Flag", (b) => b);
const back = (v: Refined<boolean, "Flag">): boolean => v.unwrap();
export const main: Main = Do(function* () {
  yield* print(show(c.parse(true)));
  yield* print(show(c.parse(true).map(back)));
  yield* print(show(c.parse(false)));
  yield* print(show(c.parse(false).map(back)));
  yield* print(show(somes(list(c.parse(true), c.parse(false))).map(back)));
  return yield* print(c.parse(true) === c.parse(true));
});
