// A number is of the kind the program wrote for the value it ends up in: also as what a `match`
// arm gives, and as what `pure` carries through `yield*`.
type Small = Between<1, 10>;
const o: Option<Int> = some(1);
const a: Natural = match(o, { some: (_) => 3, none: () => 0 });
const b: Small = match(o).case({ tag: "some" }, (_) => 2).else((_) => 9);
const c = (x: Option<Int>): Byte => match(x, { some: (_) => 200, none: () => 1 });
const d = (x: Option<Int>): number => match(x, { some: (_) => 2, none: () => 1 });
const e: NonZero = match(o, { some: (_) => (1 > 0 ? -3 : 4), none: () => 1 });
export const main: Main = Do(function* () {
  const v: Natural = yield* pure(3);
  const w: Small = yield* pure(10);
  return yield* print(a, b, c(o), d(o) / 4.0, e, v, w, 10 / e);
});
