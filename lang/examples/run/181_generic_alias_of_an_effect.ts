// A generic name for an effect keeps the type of what a step yields.
type Pair = { a: Int; b: Int };
type Stored<A> = IO<A, never, "clock">;
const load = (n: Int): Stored<Pair> => now().map((t) => ({ a: n, b: t }));
export const main: Main = Do(function* () {
  const first = yield* load(3);
  yield* print(first.a.show());
  return unit;
});
