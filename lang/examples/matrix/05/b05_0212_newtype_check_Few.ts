const c = newtype<List<Int>, "Few">("Few", (l) => l.len() < 2);
const back = (v: Refined<List<Int>, "Few">): List<Int> => v.unwrap();
export const main: Main = Do(function* () {
  yield* print(show(c.parse(list<Int>())));
  yield* print(show(c.parse(list<Int>()).map(back)));
  yield* print(show(c.parse(list<Int>(1))));
  yield* print(show(c.parse(list<Int>(1)).map(back)));
  yield* print(show(c.parse(list<Int>(1, 2))));
  yield* print(show(c.parse(list<Int>(1, 2)).map(back)));
  yield* print(show(somes(list(c.parse(list<Int>()), c.parse(list<Int>(1)), c.parse(list<Int>(1, 2)))).map(back)));
  return yield* print(c.parse(list<Int>()) === c.parse(list<Int>()));
});
