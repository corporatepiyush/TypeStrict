const keep = (v: Dict<Int, number>): Dict<Int, number> => v;
const all = Do(function* () {
  const a = keep(dict<Int, number>().set(19, 1000000000000000000000.000000));
  const b = keep(dict<Int, number>());
  const c = keep(dict<Int, number>().set(2, 1234567.5).set(0, 0.0));
  yield* print(show(list<Dict<Int, number>>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Dict<Int, number>>(a, b, c)));
  yield* print(show(some<Dict<Int, number>>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
