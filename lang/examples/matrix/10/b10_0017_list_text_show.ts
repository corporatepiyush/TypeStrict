const keep = (v: List<string>): List<string> => v;
const all = Do(function* () {
  const a = keep(list<string>("bee"));
  const b = keep(list<string>());
  const c = keep(list<string>("x y", "back\\slash", "a"));
  yield* print(show(list<List<string>>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<List<string>>(a, b, c)));
  yield* print(show(some<List<string>>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
