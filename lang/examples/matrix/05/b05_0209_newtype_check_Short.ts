const c = newtype<string, "Short">("Short", (s) => s.length() < 3);
const back = (v: Refined<string, "Short">): string => v.unwrap();
export const main: Main = Do(function* () {
  yield* print(show(c.parse("")));
  yield* print(show(c.parse("").map(back)));
  yield* print(show(c.parse("ab")));
  yield* print(show(c.parse("ab").map(back)));
  yield* print(show(c.parse("abc")));
  yield* print(show(c.parse("abc").map(back)));
  yield* print(show(c.parse("é😀")));
  yield* print(show(c.parse("é😀").map(back)));
  yield* print(show(c.parse("é😀x")));
  yield* print(show(c.parse("é😀x").map(back)));
  yield* print(show(somes(list(c.parse(""), c.parse("ab"), c.parse("abc"), c.parse("é😀"), c.parse("é😀x"))).map(back)));
  return yield* print(c.parse("") === c.parse(""));
});
