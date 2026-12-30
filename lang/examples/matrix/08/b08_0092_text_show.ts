const keep = (v: string): string => v;
const all = Do(function* () {
  const a = keep("<a&b>");
  const b = keep("{}");
  const c = keep("<a&b>");
  yield* print(show(list<string>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<string>(a, b, c)));
  yield* print(show(some<string>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
