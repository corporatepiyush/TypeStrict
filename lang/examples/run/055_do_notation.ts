const load = (name: string): IO<Int> => pure(name.length());
export const main: Main = Do(function* () {
  const a = yield* load("alpha");
  const b = yield* load("beta");
  return yield* print(a.show(), b.show(), (a + b).show());
});
