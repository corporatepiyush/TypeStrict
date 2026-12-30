const keep = (v: List<Int>): List<Int> => v;
const all = Do(function* () {
  const a = keep(list<Int>());
  const b = keep(list<Int>(-7));
  const c = keep(list<Int>(4, 9, 3));
  yield* print(show(list<List<Int>>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<List<Int>>(a, b, c)));
  yield* print(show(some<List<Int>>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
