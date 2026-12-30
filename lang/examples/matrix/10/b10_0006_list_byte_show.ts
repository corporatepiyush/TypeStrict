const keep = (v: List<Byte>): List<Byte> => v;
const all = Do(function* () {
  const a = keep(list<Byte>(0, 0));
  const b = keep(list<Byte>(0));
  const c = keep(list<Byte>(0, 1));
  yield* print(show(list<List<Byte>>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<List<Byte>>(a, b, c)));
  yield* print(show(some<List<Byte>>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
