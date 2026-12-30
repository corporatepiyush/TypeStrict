const keep = (v: Option<[Int, string]>): Option<[Int, string]> => v;
const all = Do(function* () {
  const a = keep(none<[Int, string]>());
  const b = keep(some<[Int, string]>([2, "9"]));
  const c = keep(some<[Int, string]>([-2, "10"]));
  yield* print(show(list<Option<[Int, string]>>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Option<[Int, string]>>(a, b, c)));
  yield* print(show(some<Option<[Int, string]>>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
