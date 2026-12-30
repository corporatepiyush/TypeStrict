export const main: Main = Do(function* () {
const a = none<Int>();
const b = none<Int>();
  yield* print(show(a.map((n) => n * 2)));
  yield* print(show(a.andThen((x) => b.map((y) => x + y))));
  yield* print(show(a.andThen((n) => n > 0 ? some(n) : none<Int>())));
  yield* print(a.orElse(100) + b.orElse(200));
  yield* print(a === b);
  yield* print(show(list(a, b).sorted()));
  yield* print(show(somes(list(a, b, a))));
  yield* print(match(a, { some: (s) => `got ${s.value}`, none: () => "nothing" }));
  return yield* print(show(some(a)));
});
