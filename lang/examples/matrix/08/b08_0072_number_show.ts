const keep = (v: number): number => v;
const all = Do(function* () {
  const a = keep(1000000000000000000000.000000);
  const b = keep(0.125);
  const c = keep(1000000000000000000000.000000);
  yield* print(show(list<number>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<number>(a, b, c)));
  yield* print(show(some<number>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
