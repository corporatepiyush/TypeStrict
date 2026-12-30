const keep = (v: Int): Int => v;
const all = Do(function* () {
  const a = keep(9);
  const b = keep(9223372036854775807);
  const c = keep(-8);
  yield* print(show(list<Int>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Int>(a, b, c)));
  yield* print(show(some<Int>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
