const keep = (v: Integer<"u64">): Integer<"u64"> => v;
const all = Do(function* () {
  const a = keep(18446744073709551615);
  const b = keep(1);
  const c = keep(18446744073709551615);
  yield* print(show(list<Integer<"u64">>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Integer<"u64">>(a, b, c)));
  yield* print(show(some<Integer<"u64">>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
