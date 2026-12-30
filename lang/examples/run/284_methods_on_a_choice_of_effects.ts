// A choice between a failing and a succeeding effect takes every method as one effect does.
type Shape = { tag: "c"; r: Int } | { tag: "d" };
export const main: Main = Do(function* () {
  const a = yield* (1 > 0 ? fail("no") : pure("yes")).recover((m) => pure(m + "!"));
  const b = yield* (1 > 2 ? fail("no") : pure("yes")).attempt();
  const s = yield* pure<Shape>({ tag: "c", r: 1 });
  const small: Between<1, 5> = yield* pure(5);
  return yield* print(a, show(b), show(s), small);
});
