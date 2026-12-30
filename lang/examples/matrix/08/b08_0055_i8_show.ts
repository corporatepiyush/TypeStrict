const keep = (v: Integer<"i8">): Integer<"i8"> => v;
const all = Do(function* () {
  const a = keep(0);
  const b = keep(2);
  const c = keep(8);
  yield* print(show(list<Integer<"i8">>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Integer<"i8">>(a, b, c)));
  yield* print(show(some<Integer<"i8">>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
