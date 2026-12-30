const keep = (v: Byte): Byte => v;
const all = Do(function* () {
  const a = keep(97);
  const b = keep(45);
  const c = keep(97);
  yield* print(show(list<Byte>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Byte>(a, b, c)));
  yield* print(show(some<Byte>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
