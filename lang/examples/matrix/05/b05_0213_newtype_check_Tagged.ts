type R = { a: Int; b: Int };
const c = newtype<R, "Tagged">("Tagged", (r) => r.a < r.b);
const back = (v: Refined<R, "Tagged">): R => v.unwrap();
export const main: Main = Do(function* () {
  yield* print(show(c.parse({ a: 1, b: 2 })));
  yield* print(show(c.parse({ a: 1, b: 2 }).map(back)));
  yield* print(show(c.parse({ a: 2, b: 2 })));
  yield* print(show(c.parse({ a: 2, b: 2 }).map(back)));
  yield* print(show(somes(list(c.parse({ a: 1, b: 2 }), c.parse({ a: 2, b: 2 }))).map(back)));
  return yield* print(c.parse({ a: 1, b: 2 }) === c.parse({ a: 1, b: 2 }));
});
