type E = { tag: "lit"; n: Int } | { tag: "neg"; e: E };
const same = (e: E): E => e;
export const main: Main = Do(function* () {
  const e: E = { tag: "lit", n: 1 };
  return yield* print(e === same(e));
});
