const keep = (v: Bytes): Bytes => v;
const all = Do(function* () {
  const a = keep(utf8("B"));
  const b = keep(utf8("tab\t!"));
  const c = keep(utf8("back\\slash"));
  yield* print(show(list<Bytes>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Bytes>(a, b, c)));
  yield* print(show(some<Bytes>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
