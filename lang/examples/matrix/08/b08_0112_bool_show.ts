const keep = (v: boolean): boolean => v;
const all = Do(function* () {
  const a = keep(false);
  const b = keep(true);
  const c = keep(true);
  yield* print(show(list<boolean>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<boolean>(a, b, c)));
  yield* print(show(some<boolean>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
