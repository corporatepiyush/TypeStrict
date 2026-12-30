const keep = (v: [Int, string]): [Int, string] => v;
const all = Do(function* () {
  const a = keep([1, "<a&b>"]);
  const b = keep([-1, ""]);
  const c = keep([3, "10"]);
  yield* print(show(list<[Int, string]>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<[Int, string]>(a, b, c)));
  yield* print(show(some<[Int, string]>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
